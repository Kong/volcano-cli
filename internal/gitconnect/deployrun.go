package gitconnect

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Kong/volcano-cli/internal/api"
	"github.com/Kong/volcano-cli/internal/apiclient"
	cliruntime "github.com/Kong/volcano-cli/internal/runtime"
)

var (
	// ErrDeployRunUnavailable indicates this API does not deploy from Git at
	// all: local mode without the Git deploy worker, or no GitHub App.
	ErrDeployRunUnavailable = errors.New("this Volcano API cannot start a Git deployment run")
	// ErrDeployRunNotOffered indicates an API older than on-demand runs: it
	// answers the route as missing. Pushes still deploy there.
	ErrDeployRunNotOffered = errors.New("this Volcano API does not offer on-demand Git deployment runs yet")
	// ErrProductionBranchUnresolved indicates the production branch does not
	// exist in the connected repository, or the repository has no commits.
	ErrProductionBranchUnresolved = errors.New("the production branch has no commit to deploy")
	// ErrRepositoryAccessLost indicates the project owner's GitHub connection
	// or the Volcano GitHub App installation no longer reaches the repository.
	ErrRepositoryAccessLost = errors.New("the connected repository is no longer reachable through the project owner's GitHub connection")
	// ErrReconnectRequired indicates the project owner's GitHub connection is
	// missing or expired.
	ErrReconnectRequired = errors.New("the project owner's GitHub connection is missing or expired")
	// ErrDeployRunInProgress indicates a forced request met a queued or running
	// run of the same commit that leaves unchanged resources alone.
	ErrDeployRunInProgress = errors.New("a run of the same commit is already queued or running, so it cannot be forced")
	// ErrDeployRunConnectionChanged indicates the binding changed while the run
	// was being queued. Nothing was queued; a retry reads the new binding.
	ErrDeployRunConnectionChanged = errors.New("the project's repository connection changed while the run was being queued")
	// ErrGitHubRateLimited indicates the hourly budget of GitHub reads with the
	// project owner's token is used up, or GitHub itself rate limited the read.
	ErrGitHubRateLimited = errors.New("too many GitHub reads with the project owner's token")
	// ErrDeployRunBusy indicates the platform could not check that budget, so
	// it did not ask GitHub. A later try can succeed.
	ErrDeployRunBusy = errors.New("the run could not be started now")
	// ErrDeployRunWaitTimedOut reports a run that had not ended when the CLI
	// stopped waiting for it. The run carries on.
	ErrDeployRunWaitTimedOut = errors.New("the deployment run had not ended")
)

// The refusal codes of POST /projects/{id}/git-deployment-runs.
// deployRunError is the one place that reads them. A code this CLI does not
// know still reaches the user, with the platform's own message.
const (
	codeFeatureUnavailable    = "feature_unavailable"
	codeGitConnectionNotFound = "git_connection_not_found"
	codeGitRepositoryLost     = "git_repository_access_lost"
	codeGitReconnectRequired  = "git_reconnect_required"
	codeGitRunInProgress      = "git_deployment_run_in_progress"
	codeGitConnectionChanged  = "git_connection_changed"
	codeGitBranchNotFound     = "git_branch_not_found"
	codeGitRateLimited        = "git_rate_limited"
)

const (
	deployRunPollInterval = 5 * time.Second
	// deployRunWaitTimeout matches how long 'volcano deploy' waits for the
	// deployments it starts.
	deployRunWaitTimeout = 30 * time.Minute
	// deployRunPollFailures is how many reads in a row may fail transiently
	// before the wait gives up.
	deployRunPollFailures = 5
)

// StartDeployRun starts a deployment run of the head of the project's
// production branch, as a push to it would. force deploys every configured
// function and frontend, even those a push would leave unchanged.
func (s Service) StartDeployRun(ctx context.Context, force bool) (*apiclient.GitDeploymentRun, error) {
	authenticated, err := s.current()
	if err != nil {
		return nil, err
	}
	run, err := authenticated.API.CreateGitDeploymentRun(ctx, authenticated.ProjectID, force)
	if err != nil {
		return nil, s.deployRunError(err)
	}
	return run, nil
}

// deployRunError turns a refusal to start a run into an error the command
// layer can explain. The platform's message, which can name a run, stays in
// the error, and the API error stays the cause, so the exit code still
// reports the refusal.
func (s Service) deployRunError(err error) error {
	known := map[string]error{
		codeFeatureUnavailable:    ErrDeployRunUnavailable,
		codeGitConnectionNotFound: ErrNotConnected,
		codeGitRepositoryLost:     ErrRepositoryAccessLost,
		codeGitReconnectRequired:  ErrReconnectRequired,
		codeGitRunInProgress:      ErrDeployRunInProgress,
		codeGitConnectionChanged:  ErrDeployRunConnectionChanged,
		codeGitBranchNotFound:     ErrProductionBranchUnresolved,
		codeGitRateLimited:        ErrGitHubRateLimited,
	}
	if sentinel, ok := known[api.Code(err)]; ok {
		if message := api.Message(err); message != "" {
			return api.WithCause(fmt.Errorf("%w: %s%s", sentinel, message, retryIn(err)), err)
		}
		return api.WithCause(fmt.Errorf("%w%s", sentinel, retryIn(err)), err)
	}
	switch {
	case api.Status(err) == http.StatusServiceUnavailable:
		return api.WithCause(fmt.Errorf("%w%s", ErrDeployRunBusy, retryIn(err)), err)
	case api.RouteMissing(err), api.Status(err) == http.StatusMethodNotAllowed:
		// A platform release older than on-demand runs.
		return api.WithCause(ErrDeployRunNotOffered, err)
	case api.Status(err) == http.StatusNotFound:
		// Without a code, the route's 404 means the project does not exist.
		authenticated, sessionErr := s.current()
		if sessionErr != nil {
			return sessionErr
		}
		return api.WithCause(fmt.Errorf("%w: %s", ErrProjectNotFound, authenticated.ProjectID), err)
	case api.Status(err) == http.StatusUnauthorized:
		return fmt.Errorf("%w: %w", ErrNotAuthenticated, err)
	}
	return classify(err, "failed to start a deployment run")
}

// retryIn says when the refusal's Retry-After allows another try, or nothing
// when it named no time.
func retryIn(err error) string {
	now := time.Now()
	at, ok := api.RetryAt(err, now)
	if !ok {
		return ""
	}
	return fmt.Sprintf(" (try again in %s)", max(at.Sub(now), 0).Round(time.Second))
}

// DeployRunDone reports whether a run has ended. A status this CLI does not
// know has ended too: waiting on it could only time out.
func DeployRunDone(run *apiclient.GitDeploymentRun) bool {
	switch run.Status {
	case apiclient.GitDeploymentRunStatusPending, apiclient.GitDeploymentRunStatusRunning:
		return false
	default:
		return true
	}
}

// WaitDeployRun polls run until it ends and returns it as it ended. changed
// sees the run each time its status changes.
func (s Service) WaitDeployRun(
	ctx context.Context, run *apiclient.GitDeploymentRun, changed func(*apiclient.GitDeploymentRun),
) (*apiclient.GitDeploymentRun, error) {
	if DeployRunDone(run) {
		return run, nil
	}
	authenticated, err := s.current()
	if err != nil {
		return run, err
	}
	timeout := cliruntime.NewTimer(s.deps, deployRunWaitTimeout)
	defer timeout.Stop()
	ticker := cliruntime.NewTicker(s.deps, deployRunPollInterval)
	defer ticker.Stop()

	failures := 0
	for {
		select {
		case <-ctx.Done():
			return run, ctx.Err()
		case <-timeout.C():
			return run, fmt.Errorf("%w after %s", ErrDeployRunWaitTimedOut, deployRunWaitTimeout)
		case <-ticker.C():
		}
		latest, err := authenticated.API.GetGitDeploymentRun(ctx, authenticated.ProjectID, run.Id)
		if err != nil {
			failures++
			if status := api.Status(err); (status == 0 || status >= http.StatusInternalServerError) && failures < deployRunPollFailures {
				continue
			}
			return run, classify(err, "failed to get deployment run "+run.Id.String())
		}
		failures = 0
		if latest.Status != run.Status {
			changed(latest)
		}
		run = latest
		if DeployRunDone(run) {
			return run, nil
		}
	}
}
