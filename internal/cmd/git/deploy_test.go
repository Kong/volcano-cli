package git

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Kong/volcano-cli/internal/api"
	cliconfig "github.com/Kong/volcano-cli/internal/config"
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
	assert.Contains(t, out, "Started deployment run "+gitRunID+" of main at 6f2b1c9")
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
	assert.Contains(t, out, "Started deployment run "+gitRunID)
	assert.Contains(t, out, "See what it deploys with: volcano deployments list")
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
		{"auto_deploy_disabled", "Turn it on with 'volcano git auto-deploy on'"},
		{"nothing_to_deploy", "See what a push deploys with 'volcano git status'"},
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

func TestDeployOnAProjectThatDoesNotExist(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.projectMissing = true

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "the selected project does not exist")
}

func TestDeployExplainsTypedRefusals(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
		want   []string
	}{
		{http.StatusNotFound, "git_not_connected", []string{
			"this project is not connected to a repository", "Connect one with volcano git connect",
		}},
		{http.StatusUnprocessableEntity, "production_branch_not_found", []string{
			"the production branch or its head commit could not be found in the repository: branch main does not exist",
			"set it with volcano git production-branch <branch>",
		}},
		{http.StatusConflict, "repository_access_lost", []string{
			"the Volcano GitHub App can no longer read the connected repository: branch main does not exist",
			"Give the Volcano GitHub App access to the repository on GitHub",
		}},
		// A code this CLI does not know keeps the platform's own words.
		{http.StatusConflict, "something_new", []string{
			"failed to start a deployment run: HTTP 409: branch main does not exist",
		}},
	} {
		setGitCommandTestHome(t)
		gitAPI := newGitAPI(t)
		gitAPI.connected = "octo/storefront"
		gitAPI.runStatus, gitAPI.runCode, gitAPI.runMessage = tc.status, tc.code, "branch main does not exist"

		_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")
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
		assert.Contains(t, err.Error(), "this Volcano API cannot start a Git deployment run on demand", tc.name)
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
