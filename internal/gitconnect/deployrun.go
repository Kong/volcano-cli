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
	// ErrDeployRunUnavailable indicates the API cannot start a deployment run
	// on demand: it answers the route as missing, which is what a platform
	// release older than on-demand runs does.
	ErrDeployRunUnavailable = errors.New("this Volcano API cannot start a Git deployment run on demand")
	// ErrProductionBranchUnresolved indicates the platform could not find the
	// production branch, or its head commit, in the connected repository.
	ErrProductionBranchUnresolved = errors.New("the production branch or its head commit could not be found in the repository")
	// ErrRepositoryAccessLost indicates the Volcano GitHub App installation the
	// project was connected through can no longer read the repository.
	ErrRepositoryAccessLost = errors.New("the Volcano GitHub App can no longer read the connected repository")
	// ErrDeployRunWaitTimedOut reports a run that had not ended when the CLI
	// stopped waiting for it. The run carries on.
	ErrDeployRunWaitTimedOut = errors.New("the deployment run had not ended")
)

// The refusal codes of POST /projects/{id}/git-deployment-runs. They are
// provisional: the platform has not published them yet, so they live here,
// and deployRunError is the one place that reads them. A code this CLI does
// not know still reaches the user, with the platform's own message.
const (
	codeGitNotConnected           = "git_not_connected"
	codeProductionBranchNotFound  = "production_branch_not_found"
	codeProductionBranchUnresolve = "production_branch_unresolved"
	codeRepositoryAccessLost      = "repository_access_lost"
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
		return nil, s.deployRunError(ctx, err)
	}
	return run, nil
}

// deployRunError turns a refusal to start a run into an error the command
// layer can explain. The API error stays the cause, so the exit code still
// reports the refusal.
func (s Service) deployRunError(ctx context.Context, err error) error {
	switch api.Code(err) {
	case codeGitNotConnected:
		return api.WithCause(ErrNotConnected, err)
	case codeProductionBranchNotFound, codeProductionBranchUnresolve:
		return api.WithCause(fmt.Errorf("%w: %s", ErrProductionBranchUnresolved, api.Message(err)), err)
	case codeRepositoryAccessLost:
		return api.WithCause(fmt.Errorf("%w: %s", ErrRepositoryAccessLost, api.Message(err)), err)
	}
	switch {
	case api.RouteMissing(err), api.Status(err) == http.StatusMethodNotAllowed:
		return api.WithCause(ErrDeployRunUnavailable, err)
	case api.Status(err) == http.StatusNotFound:
		// Like the binding read, the route answers 404 for a project with no
		// repository and for a project that does not exist.
		return api.WithCause(s.explainNotFound(ctx), err)
	case api.Status(err) == http.StatusUnauthorized:
		return fmt.Errorf("%w: %w", ErrNotAuthenticated, err)
	}
	return classify(err, "failed to start a deployment run")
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
