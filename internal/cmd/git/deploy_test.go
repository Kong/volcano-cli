package git

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Kong/volcano-cli/internal/api"
	cliconfig "github.com/Kong/volcano-cli/internal/config"
	cliruntime "github.com/Kong/volcano-cli/internal/runtime"
)

// A plain deploy asks for no force, and follows the run until it ends.
func TestDeployWaitsForTheRunToSucceed(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{
		{"status": "pending"},
		{"status": "running"},
		{"status": "succeeded", "completed_at": "2026-12-01T00:01:00Z"},
	}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.NoError(t, err)

	body, starts, reads := gitAPI.sentRunBody()
	assert.Equal(t, 1, starts)
	assert.NotContains(t, body, "force", "force is only sent when asked for")
	assert.Equal(t, 2, reads)
	assert.Contains(t, out, "Deploying main at 6f2b1c9: run "+gitRunID)
	assert.Contains(t, out, "have not changed stay on their current deployment. Pass --force to deploy them all.")
	assert.Contains(t, out, "  running\n")
	assert.Contains(t, out, "Deployment run "+gitRunID+" succeeded")
}

func TestDeployForceSendsForce(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{{"status": "pending"}, {"status": "succeeded"}}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy", "--force")
	require.NoError(t, err)

	body, _, _ := gitAPI.sentRunBody()
	assert.Equal(t, map[string]any{"force": true}, body)
	assert.Contains(t, out, "--force: every configured function and frontend deploys, changed or not.")
	assert.NotContains(t, out, "Pass --force")
}

// A project that turned skipping off deploys everything anyway, so --force is
// not offered.
func TestDeployDoesNotOfferForceWhereNothingIsSkipped(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{{"status": "succeeded", "skip_unchanged": false}}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.NoError(t, err)
	assert.NotContains(t, out, "--force")
}

func TestDeployNoWaitReturnsOnceRecorded(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy", "--no-wait")
	require.NoError(t, err)

	_, starts, reads := gitAPI.sentRunBody()
	assert.Equal(t, 1, starts)
	assert.Zero(t, reads, "the run is not followed")
	assert.Contains(t, out, "Deploying main at 6f2b1c9: run "+gitRunID)
	assert.Contains(t, out, "See what it deploys with: volcano deployments list")
}

// The start can return a run that already ended, such as an earlier run of
// the same commit. --no-wait does not hide how it ended.
func TestDeployNoWaitReportsARunThatAlreadyEnded(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{
		{"status": "skipped", "error": map[string]any{"code": "nothing_to_deploy", "message": "nothing deployed"}},
	}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy", "--no-wait", "--json")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "deployed nothing (nothing_to_deploy)")
	_, _, reads := gitAPI.sentRunBody()
	assert.Zero(t, reads)

	var run map[string]any
	require.NoError(t, json.NewDecoder(strings.NewReader(out)).Decode(&run), out)
	assert.Equal(t, "skipped", run["status"])
}

// A read the server fails is tried again, a few times.
func TestDeployRetriesTransientRunReads(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runReadStatus, gitAPI.runReadFailures = http.StatusServiceUnavailable, 2
	gitAPI.runSteps = []map[string]any{{"status": "pending"}, {"status": "succeeded"}}

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.NoError(t, err)
	_, _, reads := gitAPI.sentRunBody()
	assert.Equal(t, 3, reads)
}

func TestDeployStopsAfterRepeatedTransientFailures(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runReadStatus = http.StatusServiceUnavailable

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "stopped waiting for deployment run "+gitRunID+", which carries on")
	_, _, reads := gitAPI.sentRunBody()
	assert.Equal(t, 5, reads)
}

func TestDeployStopsWaitingAtTheTimeout(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"

	_, err := executeGitCommandWith(t, gitAPI.serve(), nil, func(deps *cliruntime.Deps) {
		deps.NewTicker = func(time.Duration) cliruntime.Ticker { return neverTicker{} }
		deps.NewTimer = func(time.Duration) cliruntime.Timer { return firedTimer{} }
	}, "", "deploy")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "stopped waiting for deployment run "+gitRunID+", which carries on")
	assert.Contains(t, err.Error(), "the deployment run had not ended after 30m0s")
}

// --json prints only the run as it ended, so a script can parse stdout.
func TestDeployJSONPrintsTheEndedRun(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{{"status": "pending"}, {"status": "succeeded"}}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy", "--json")
	require.NoError(t, err)

	var run map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &run), out)
	assert.Equal(t, gitRunID, run["id"])
	assert.Equal(t, "succeeded", run["status"])
}

// A failed run fails the command, and the JSON still carries the run.
func TestDeployFailsWhenTheRunFails(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{
		{"status": "pending"},
		{"status": "failed", "error": map[string]any{"code": "source_invalid", "message": "volcano/functions/api has no handler"}},
	}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy", "--json")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "deployment run "+gitRunID+" failed (source_invalid): volcano/functions/api has no handler")

	// The harness writes the command's error after stdout, so read the first
	// value only.
	var run map[string]any
	require.NoError(t, json.NewDecoder(strings.NewReader(out)).Decode(&run), out)
	assert.Equal(t, "failed", run["status"])
}

func TestDeployFailsWhenTheRunDeploysNothing(t *testing.T) {
	for _, tc := range []struct {
		code string
		hint string
	}{
		{"nothing_to_deploy", "See what a push deploys with 'volcano git status'"},
		{"disconnected", ""},
	} {
		setGitCommandTestHome(t)
		gitAPI := newGitAPI(t)
		gitAPI.connected = "octo/storefront"
		gitAPI.runSteps = []map[string]any{
			{"status": "pending"},
			{"status": "skipped", "error": map[string]any{"code": tc.code, "message": "nothing deployed"}},
		}

		_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
		require.Error(t, err, tc.code)
		assert.Contains(t, err.Error(), "deployed nothing ("+tc.code+"): nothing deployed", tc.code)
		assert.Contains(t, err.Error(), tc.hint, tc.code)
		assert.NotContains(t, err.Error(), "auto-deploy", tc.code)
	}
}

func TestDeployFailsWhenANewerPushReplacesTheRun(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{{"status": "pending"}, {"status": "superseded"}}

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "a newer push replaced it before it started")
}

// A status this CLI does not know ends the wait and counts as a failure.
func TestDeployTreatsAnUnknownStatusAsAFailure(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{{"status": "pending"}, {"status": "canceled"}}

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "deployment run "+gitRunID+" canceled")
}

func TestDeployReportsALostRunRead(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runReadStatus = http.StatusForbidden

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "stopped waiting for deployment run "+gitRunID+", which carries on")
	assert.Equal(t, http.StatusForbidden, api.Status(err), "the exit code reports the refusal")
}

func TestDeployOnAProjectWithNothingConnected(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "this project is not connected to a repository")
	assert.Contains(t, err.Error(), "Connect one with volcano git connect")
	assert.Equal(t, http.StatusNotFound, api.Status(err))
}

// Without a code, the route's 404 is the project itself.
func TestDeployOnAProjectThatDoesNotExist(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.projectMissing = true

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "the selected project does not exist: "+gitProjectID)
	assert.Equal(t, http.StatusNotFound, api.Status(err))
}

func TestDeployExplainsTypedRefusals(t *testing.T) {
	for _, tc := range []struct {
		status  int
		code    string
		message string
		want    []string
	}{
		{http.StatusBadRequest, "feature_unavailable", "This Volcano deployment does not deploy from Git.", []string{
			"this Volcano API cannot start a Git deployment run: This Volcano deployment does not deploy from Git.",
			"If this is local mode, that is expected", "Run against the cloud API",
		}},
		{http.StatusForbidden, "git_repository_access_lost", "The repository is no longer reachable.", []string{
			"the connected repository is no longer reachable through the project owner's GitHub connection: The repository is no longer reachable.",
			"Give the Volcano GitHub App access to the repository on GitHub",
		}},
		{http.StatusConflict, "git_reconnect_required", "The owner must reconnect GitHub, then try again.", []string{
			"the project owner's GitHub connection is missing or expired: The owner must reconnect GitHub",
			"The project owner must reconnect GitHub to Volcano",
		}},
		{http.StatusConflict, "git_deployment_run_in_progress", "Try again once run " + gitRunID + " ends.", []string{
			"a run of the same commit is already queued or running, so it cannot be forced: Try again once run " + gitRunID,
			"Run volcano git deploy without --force to follow that run",
		}},
		{http.StatusConflict, "git_connection_changed", "Try again.", []string{
			"the project's repository connection changed while the run was being queued",
			"Nothing was queued. Run volcano git status",
		}},
		{http.StatusUnprocessableEntity, "git_branch_not_found", "The production branch was not found.", []string{
			"the production branch has no commit to deploy: The production branch was not found.",
			"change it with volcano git production-branch <branch>",
		}},
		{http.StatusTooManyRequests, "git_rate_limited", "Try again after Retry-After.", []string{
			"too many GitHub reads with the project owner's token: Try again after Retry-After. (try again in 2m0s)",
			"spends the project owner's hourly budget of GitHub reads",
		}},
		// The budget could not be read; the refusal has no code.
		{http.StatusServiceUnavailable, "", "The run could not be started now.", []string{
			"the run could not be started now (try again in 2m0s)",
			"Nothing was queued. Run this command again shortly",
		}},
		// A code this CLI does not know keeps the platform's own words.
		{http.StatusConflict, "something_new", "Something new happened.", []string{
			"failed to start a deployment run: HTTP 409: Something new happened.",
		}},
		// A read-only project access token is refused without a code.
		{http.StatusForbidden, "", "This token is read-only.", []string{
			"failed to start a deployment run: HTTP 403: This token is read-only.",
		}},
	} {
		setGitCommandTestHome(t)
		gitAPI := newGitAPI(t)
		gitAPI.connected = "octo/storefront"
		gitAPI.runStatus, gitAPI.runCode, gitAPI.runMessage = tc.status, tc.code, tc.message
		gitAPI.runRetryAfter = "120"

		_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy", "--force")
		require.Error(t, err, tc.code)
		for _, want := range tc.want {
			assert.Contains(t, err.Error(), want, tc.code)
		}
		assert.Equal(t, tc.status, api.Status(err), "%s: the exit code reports the refusal", tc.code)
	}
}

// A platform release without on-demand runs answers the route as missing.
func TestDeployWhereTheAPICannotStartARun(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*gitAPI)
	}{
		{"bare 404", func(a *gitAPI) { a.runRouteMissing = true }},
		{"405", func(a *gitAPI) { a.runStatus = http.StatusMethodNotAllowed }},
	} {
		setGitCommandTestHome(t)
		gitAPI := newGitAPI(t)
		gitAPI.connected = "octo/storefront"
		tc.setup(gitAPI)

		_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
		require.Error(t, err, tc.name)
		assert.Contains(t, err.Error(), "this Volcano API does not offer on-demand Git deployment runs yet", tc.name)
		assert.Contains(t, err.Error(), "Push to the production branch to deploy instead", tc.name)
	}
}

// CI and agents hold project access tokens, which this route accepts.
func TestDeployWorksWithAProjectAccessToken(t *testing.T) {
	setGitCommandTestHome(t)
	setGitCommandTestToken(t, cliconfig.ProjectTokenPrefix+"token")
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{{"status": "succeeded"}}

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.NoError(t, err)
	assert.Zero(t, gitAPI.accountRouteReads(), "nothing account-scoped is read")
}

func TestDeployTakesNoArguments(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy", "main")
	require.Error(t, err)
	_, starts, _ := gitAPI.sentRunBody()
	assert.Zero(t, starts)
}

// neverTicker never ticks, so only the timer can end a wait.
type neverTicker struct{}

func (neverTicker) C() <-chan time.Time { return nil }

func (neverTicker) Reset(time.Duration) {}

func (neverTicker) Stop() {}

// Text from the platform is printed without terminal control characters.
func TestDeployStripsControlCharactersFromTheRun(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{
		{"status": "pending"},
		{"status": "odd\x1b[2J", "error": map[string]any{"code": "bad\x1b[31m", "message": "boom\x1b[0m"}},
	}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "\x1b")
	assert.NotContains(t, out, "\x1b")
}
