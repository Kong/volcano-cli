package git

import (
	"encoding/json"
	"maps"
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

const (
	appMigrationRunID    = "2f6a1d3e-8b4c-4e7f-9a0d-5c3b2e1f4a60"
	eventsMigrationRunID = "7c2e9b4a-1d3f-4a6e-8b5c-0f9d2e3a1b47"
)

func gitMigrationRun(id, database, status string, extra map[string]any) map[string]any {
	run := map[string]any{
		"id":         id,
		"database":   map[string]any{"type": "database", "id": "0b9c3f5e-2a41-4d7e-9f0a-6c8e1d2b3a45", "name": database},
		"status":     status,
		"phase":      "rehearse",
		"source":     "git",
		"warnings":   []any{},
		"created_at": "2026-12-01T00:00:00Z",
		"updated_at": "2026-12-01T00:00:00Z",
	}
	maps.Copy(run, extra)
	return run
}

func migrationFailedRun() map[string]any {
	return map[string]any{
		"status":           "failed",
		"apply_migrations": true,
		"error":            map[string]any{"code": "migration_failed", "message": "database app: 002_orders.sql failed at line 3 (SQLSTATE 42P01)"},
		"migration_runs": []any{
			map[string]any{"id": appMigrationRunID, "database": map[string]any{"type": "database", "id": "0b9c3f5e-2a41-4d7e-9f0a-6c8e1d2b3a45", "name": "app"}},
			map[string]any{"id": eventsMigrationRunID, "database": map[string]any{"type": "database", "id": "1c8d4e6f-3b52-4f8e-8a1b-7d9e2f3c4b56", "name": "events"}},
		},
	}
}

// A run that failed on a migration shows the file that failed and the
// database's error, and says to fix the file and push.
func TestDeployShowsTheMigrationFileThatFailed(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{{"status": "running"}, migrationFailedRun()}
	gitAPI.migrationRuns = map[string]map[string]any{
		appMigrationRunID: gitMigrationRun(appMigrationRunID, "app", "failed", map[string]any{
			"error": map[string]any{"code": "migration_failed", "message": "002_orders.sql failed at line 3 (SQLSTATE 42P01)"},
			"files": []any{
				map[string]any{"name": "001_init.sql", "outcome": "already_applied"},
				map[string]any{"name": "002_orders.sql", "outcome": "failed", "error": map[string]any{
					"message": `relation "customers" does not exist`, "sqlstate": "42P01", "line": 3,
				}},
			},
		}),
		eventsMigrationRunID: gitMigrationRun(eventsMigrationRunID, "events", "succeeded", nil),
	}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "(migration_failed)")
	assert.Contains(t, err.Error(), "Fix the file and push again")
	assert.Contains(t, err.Error(), "volcano cloud databases migration runs get "+appMigrationRunID+" -d app")
	assert.NotContains(t, err.Error(), "customers", "the database's message stays out of the error")
	assert.Contains(t, out, "Database app: migration run "+appMigrationRunID+" failed in rehearse (migration_failed)")
	assert.Contains(t, out, "002_orders.sql")
	assert.Contains(t, out, `relation "customers" does not exist (SQLSTATE 42P01, line 3)`)
	assert.NotContains(t, out, "Database events", "a migration run that succeeded is not shown")
}

func TestDeployExplainsAChangedAppliedFile(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	run := migrationFailedRun()
	run["migration_runs"] = run["migration_runs"].([]any)[:1]
	gitAPI.runSteps = []map[string]any{run}
	gitAPI.migrationRuns = map[string]map[string]any{
		appMigrationRunID: gitMigrationRun(appMigrationRunID, "app", "failed", map[string]any{
			"phase": "plan",
			"error": map[string]any{"code": "checksum_mismatch", "message": "001_init.sql changed after it was applied"},
		}),
	}

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Put its recorded content back in the repository")
}

// A migration run that cannot be read still leaves the command to report the
// deployment run, with the command that shows it.
func TestDeployNamesAMigrationRunItCouldNotRead(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{migrationFailedRun()}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "(migration_failed)")
	assert.Contains(t, err.Error(), "volcano cloud databases migration runs get "+eventsMigrationRunID+" -d events")
	assert.Contains(t, out, "Could not read migration run "+appMigrationRunID)
}

// JSON output carries the run, and reads no migration run.
func TestDeployJSONDoesNotReadMigrationRuns(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	gitAPI.runSteps = []map[string]any{migrationFailedRun()}

	out, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy", "--json")

	require.Error(t, err)
	var run map[string]any
	require.NoError(t, json.NewDecoder(strings.NewReader(out)).Decode(&run), out)
	assert.Equal(t, "failed", run["status"])
	assert.NotContains(t, out, "Could not read")
}

// A lost history is recovered by recording only the files already applied,
// never every local file: the push's new files must still run.
func TestDeployExplainsALostHistory(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	run := migrationFailedRun()
	run["migration_runs"] = run["migration_runs"].([]any)[:1]
	gitAPI.runSteps = []map[string]any{run}
	gitAPI.migrationRuns = map[string]map[string]any{
		appMigrationRunID: gitMigrationRun(appMigrationRunID, "app", "failed", map[string]any{
			"phase": "plan",
			"error": map[string]any{"code": "history_missing", "message": "the migration history of this database was lost"},
		}),
	}

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "volcano cloud databases migration baseline -d app -f <file>")
	assert.NotContains(t, err.Error(), "--all")
}

// A run no file failed points at the run, not at a file to fix.
func TestDeployDoesNotBlameAFileForARunNoFileFailed(t *testing.T) {
	setGitCommandTestHome(t)
	gitAPI := newGitAPI(t)
	gitAPI.connected = "octo/storefront"
	run := migrationFailedRun()
	run["migration_runs"] = run["migration_runs"].([]any)[:1]
	gitAPI.runSteps = []map[string]any{run}
	gitAPI.migrationRuns = map[string]map[string]any{
		appMigrationRunID: gitMigrationRun(appMigrationRunID, "app", "failed", map[string]any{
			"phase": "backup",
			"error": map[string]any{"code": "backup_failed", "message": "the backup did not finish"},
		}),
	}

	_, err := executeGitCommand(t, gitAPI.serve(), nil, "", "deploy")

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "Fix the file")
	assert.Contains(t, err.Error(), "See the whole run with 'volcano cloud databases migration runs get "+appMigrationRunID+" -d app'")
}
