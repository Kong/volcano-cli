package git

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	cliconfig "github.com/Kong/volcano-cli/internal/config"
	cliruntime "github.com/Kong/volcano-cli/internal/runtime"
)

const (
	gitProjectID    = "33333333-3333-4333-8333-333333333333"
	gitConnectionID = "77777777-7777-4777-8777-777777777777"
	otherConnection = "88888888-8888-4888-8888-888888888888"
	gitInstallation = int64(4242)
	otherInstall    = int64(4343)
	gitRepositoryID = int64(90210)
	otherRepoID     = int64(90211)
	connectionPath  = "/projects/" + gitProjectID + "/git-connection"
	deploySettings  = "/projects/" + gitProjectID + "/git-deploy-settings"
	connectionsPath = "/user/git/connections"
	sourceExport    = "/projects/" + gitProjectID + "/source-export"
	gitRunID        = "99999999-9999-4999-8999-999999999999"

	originRemoteOutput = "origin\tgit@github.com:octo/storefront.git (fetch)\n" +
		"origin\tgit@github.com:octo/storefront.git (push)\n"
)

func setGitCommandTestHome(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("VOLCANO_TOKEN", "")
	t.Setenv("VOLCANO_PROJECT_ID", "")
	t.Setenv("VOLCANO_API_URL", "")
	t.Setenv("VOLCANO_WEB_URL", "https://volcano.test")
	t.Setenv("VOLCANO_FIRST_PARTY_DEVICE_CLIENT_ID", "")

	setGitCommandTestToken(t, "token")
}

// setGitCommandTestToken saves a credential for the selected project, so a test
// can run the same commands with an account token or a project access token.
func setGitCommandTestToken(t *testing.T, token string) {
	t.Helper()
	cfg := &cliconfig.Config{
		UserToken:      token,
		CurrentProject: &cliconfig.ProjectConfig{ID: gitProjectID, Name: "Storefront"},
	}
	require.NoError(t, cfg.Save())
}

// gitRunner records every git invocation so tests can assert the CLI only ever
// reads the local repository — no remote is written, and no credential is
// stored in .git/config.
type gitRunner struct {
	mu sync.Mutex
	// stdout answers `git remote -v`.
	stdout string
	// outputs answers any other command by its full command line. A command with
	// no entry fails, which is what git does for an unset config key — the
	// commands behind PushRemote read that as "the configuration does not say".
	outputs map[string]string
	// failConfig makes a config read fail the way a malformed config does,
	// which is not the same as a key being unset.
	failConfig bool
	commands   []string
}

func (r *gitRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	command := strings.TrimSpace(name + " " + strings.Join(args, " "))
	r.commands = append(r.commands, command)
	switch command {
	case "git remote -v":
		return []byte(r.stdout), nil
	case "git branch --show-current":
		// Detached HEAD, unless a test says otherwise: prints nothing, exits 0.
		return []byte(r.outputs[command]), nil
	default:
		if out, ok := r.outputs[command]; ok {
			return []byte(out), nil
		}
		if r.failConfig {
			return nil, exitStatus(128)
		}
		// An unset config key, which git signals with exit status 1 and nothing
		// else — the code tells that apart from a real failure.
		return nil, exitStatus(1)
	}
}

// exitStatus builds a real *exec.ExitError carrying code, by running a command
// that exits with it. ProcessState cannot be constructed by hand.
func exitStatus(code int) error {
	return exec.Command("sh", "-c", "exit "+strconv.Itoa(code)).Run()
}

func (r *gitRunner) ran() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.commands...)
}

func executeGitCommand(t *testing.T, server *httptest.Server, runner *gitRunner, stdin string, args ...string) (string, error) {
	t.Helper()
	return executeGitCommandWith(t, server, runner, nil, stdin, args...)
}

// executeGitCommandWith is executeGitCommand with deps adjusted by change,
// such as a timer that fires at once.
func executeGitCommandWith(
	t *testing.T, server *httptest.Server, runner *gitRunner, change func(*cliruntime.Deps), stdin string, args ...string,
) (string, error) {
	t.Helper()
	deps := cliruntime.Deps{
		HTTPClient: server.Client(),
		APIBaseURL: server.URL,
		NewTicker:  func(time.Duration) cliruntime.Ticker { return tickNow{} },
	}
	if runner != nil {
		deps.GitCommandRunner = runner
	}
	if change != nil {
		change(&deps)
	}

	cmd := New(deps)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(bytes.NewBufferString(stdin))
	cmd.SetArgs(args)

	err := cmd.Execute()
	return out.String(), err
}

// gitAPI is a fake platform. Installations are keyed by connection and repos by
// installation, so a test can lay out a resolve walk that actually has to keep
// looking rather than finding the answer on its first try.
type gitAPI struct {
	t *testing.T
	// connected is the repo the project is bound to, empty for none.
	connected string
	// connectedRoot is that binding's root directory.
	connectedRoot string
	// connectedRepoID overrides the bound repository's id. Left zero it is
	// derived from the name, so a binding to another repository really is
	// another repository — the id is what decides a replacement, not the name.
	connectedRepoID int64
	// connectedInstallation overrides the binding's installation id, which a
	// reinstall of the App changes.
	connectedInstallation int64
	// connectedBranch overrides the binding's cached production branch, which
	// goes stale when the repository's GitHub default branch moves.
	connectedBranch string
	// branchPinned marks connectedBranch as the project's own choice rather
	// than the repository's default, which a rename on GitHub then leaves
	// alone.
	branchPinned bool
	// branchStatus and branchMessage make the production-branch route refuse.
	branchStatus  int
	branchMessage string
	// connectedAfterRead makes the binding change on the next read, modelling
	// something else repointing the project while a prompt is open.
	connectedAfterRead string
	// disconnectAfterRead is the same for a binding that goes away.
	disconnectAfterRead bool
	// projectMissing makes GET /projects/{id} answer 404, which is what a
	// deleted project or a VOLCANO_PROJECT_ID naming nothing looks like.
	projectMissing bool
	// projectReadStatus fails only GET /projects/{id}, leaving the binding read
	// to answer its own 404 — the shape where the project can be neither
	// confirmed nor ruled out.
	projectReadStatus int
	// rootAfterRead changes only the binding's root directory on the next read,
	// leaving the repository alone.
	rootAfterRead string
	// pinAfterRead pins the binding's current branch on the next read, leaving
	// the branch name and updated_at alone.
	pinAfterRead bool
	// connectionUpdated overrides the binding's updated_at, which the platform
	// bumps whenever the row really changes.
	connectionUpdated string

	connections               []map[string]any
	installationsByConnection map[string][]map[string]any
	reposByInstallation       map[int64][]map[string]any
	// installationsStatus overrides the installations response per connection,
	// so a test can make one connection fail while another still answers.
	installationsStatus map[string]int
	// repositoriesStatus overrides the repositories response per installation.
	repositoriesStatus map[int64]int

	autoDeploy      bool
	deployFunctions bool
	applyMigrations bool
	frontend        string
	frontendRoot    string
	// providerStatus overrides the response on the routes that reach the git
	// provider. The project's own binding routes are excluded on purpose: they
	// only read the database, so the real server cannot answer 503 there.
	providerStatus int
	// projectStatus overrides the response on the project binding routes.
	projectStatus int
	// deploySettingsStatus fails only the deploy-settings read, which the
	// commands tolerate without failing the connect.
	deploySettingsStatus int

	// rootStatus and rootMessage make the root-directory route refuse.
	rootStatus  int
	rootMessage string
	// settingsWriteStatus and settingsWriteMessage make the deploy-settings
	// write refuse.
	settingsWriteStatus  int
	settingsWriteMessage string

	// sourceMode is the project's source of truth, "platform" when empty, and
	// sourceExportedAt marks the one-time export as used.
	sourceMode       string
	sourceExportedAt string
	// sourceStatus fails the source-state read, as local mode does with 501.
	sourceStatus int
	// exportStatus and exportMessage make the export refuse.
	exportStatus  int
	exportMessage string
	// exportResult is what a successful export reports.
	exportResult map[string]any
	// cancelStatus and cancelMessage make the cancel refuse.
	cancelStatus  int
	cancelMessage string
	// cancelConsumes marks the export as used when it is canceled, as the
	// platform does once the first commit was reserved.
	cancelConsumes bool

	// runStatus, runCode and runMessage make the deployment-run start refuse.
	runStatus  int
	runCode    string
	runMessage string
	// runRetryAfter is the refusal's Retry-After header, when set.
	runRetryAfter string
	// runRouteMissing answers the start the way a platform without on-demand
	// runs does: a bare 404 from the router, not the API's JSON error.
	runRouteMissing bool
	// runSteps are the run as successive reads report it, the last repeated;
	// the start answers the first. Empty means a run that stays pending.
	runSteps []map[string]any
	// runReadStatus fails every run read after the start; runReadFailures
	// limits that to the first reads, zero meaning all of them.
	runReadStatus   int
	runReadFailures int
	// migrationRuns are the migration runs a deployment run lists, by id;
	// one missing answers 404.
	migrationRuns map[string]map[string]any

	mu          sync.Mutex
	connectBody map[string]any
	// runBody is what the deployment-run start was sent, nil when it was sent
	// nothing; runStarts and runReads count calls.
	runBody   map[string]any
	runStarts int
	runReads  int
	// exportBody is what the export was sent; exports and cancels count calls.
	exportBody map[string]any
	exports    int
	cancels    int
	// rootBody is what the root-directory route was sent.
	rootBody map[string]any
	// settingsBody is what the deploy-settings write was sent.
	settingsBody map[string]any
	// branchBody is what the production-branch route was sent.
	branchBody      map[string]any
	deleted         bool
	connectionReads int
	// accountReads counts the calls to the caller's own GitHub routes, which
	// hang off the account rather than the project.
	accountReads int
}

func newGitAPI(t *testing.T) *gitAPI {
	t.Helper()
	return &gitAPI{
		t:           t,
		connections: []map[string]any{githubConnection(gitConnectionID, "octo")},
		installationsByConnection: map[string][]map[string]any{
			gitConnectionID: {installation(gitInstallation, "octo", "User", "all")},
		},
		reposByInstallation: map[int64][]map[string]any{
			gitInstallation: {repository("octo/storefront")},
		},
		installationsStatus: map[string]int{},
		repositoriesStatus:  map[int64]int{},
		autoDeploy:          true,
		deployFunctions:     true,
	}
}

func (a *gitAPI) serve() *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(a.handle))
	a.t.Cleanup(server.Close)
	return server
}

func (a *gitAPI) handle(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/user/git/") {
		a.mu.Lock()
		a.accountReads++
		a.mu.Unlock()
	}
	if a.providerStatus != 0 && strings.HasPrefix(r.URL.Path, "/user/git/") {
		writeGitJSON(a.t, w, a.providerStatus, map[string]any{"error": "git provider integration is not configured"})
		return
	}
	if a.projectStatus != 0 && strings.HasPrefix(r.URL.Path, "/projects/") {
		writeGitJSON(a.t, w, a.projectStatus, map[string]any{"error": "upstream unavailable"})
		return
	}

	switch {
	case r.Method == http.MethodGet && isProjectPath(r.URL.Path):
		a.serveProject(w, r)
	case r.Method == http.MethodGet && r.URL.Path == connectionsPath:
		writeGitJSON(a.t, w, http.StatusOK, map[string]any{"connections": a.connections})
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/installations"):
		a.serveInstallations(w, r)
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/repositories"):
		a.serveRepositories(w, r)
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/git-connection"):
		a.serveConnection(w)
	case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/git-connection"):
		a.serveConnect(w, r)
	case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/git-connection/root-directory"):
		a.serveRootDirectory(w, r)
	case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/git-connection/production-branch"):
		a.serveProductionBranch(w, r)
	case r.Method == http.MethodDelete && strings.HasSuffix(r.URL.Path, "/git-connection"):
		a.serveDisconnect(w)
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/source-export"):
		a.serveSourceState(w)
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/source-export"):
		a.serveExport(w, r)
	case r.Method == http.MethodDelete && strings.HasSuffix(r.URL.Path, "/source-export"):
		a.serveCancelExport(w)
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/git-deployment-runs"):
		a.serveStartRun(w, r)
	case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/git-deployment-runs/"):
		a.serveRun(w)
	case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/migration-runs/"):
		a.serveMigrationRun(w, r)
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/git-deploy-settings"):
		a.serveDeploySettings(w)
	case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/git-deploy-settings"):
		a.serveUpdateDeploySettings(w, r)
	default:
		http.NotFound(w, r)
	}
}

// connectionOf reads the connection id out of
// /user/git/connections/{id}/installations[/{installationId}/repositories].
func connectionOf(path string) string {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	if len(segments) < 4 {
		return ""
	}
	return segments[3]
}

// installationOf reads the installation id out of
// /user/git/connections/{id}/installations/{installationId}/repositories.
func installationOf(t *testing.T, path string) int64 {
	t.Helper()
	segments := strings.Split(strings.Trim(path, "/"), "/")
	require.Len(t, segments, 7, "unexpected repositories path %q", path)
	id, err := strconv.ParseInt(segments[5], 10, 64)
	require.NoError(t, err)
	return id
}

func (a *gitAPI) serveInstallations(w http.ResponseWriter, r *http.Request) {
	connection := connectionOf(r.URL.Path)
	if status := a.installationsStatus[connection]; status != 0 {
		writeGitJSON(a.t, w, status, map[string]any{"error": "github rejected the token for " + connection})
		return
	}
	writeGitJSON(a.t, w, http.StatusOK, map[string]any{
		"installations": a.installationsByConnection[connection],
	})
}

func (a *gitAPI) serveRepositories(w http.ResponseWriter, r *http.Request) {
	id := installationOf(a.t, r.URL.Path)
	if status := a.repositoriesStatus[id]; status != 0 {
		writeGitJSON(a.t, w, status, map[string]any{"error": "github rejected the request"})
		return
	}
	writeGitJSON(a.t, w, http.StatusOK, map[string]any{
		"repositories": a.reposByInstallation[id],
	})
}

func (a *gitAPI) currentInstallation() int64 {
	if a.connectedInstallation != 0 {
		return a.connectedInstallation
	}
	return gitInstallation
}

// isProjectPath matches "/projects/{id}" and nothing below it, so any project
// id a test selects is served.
func isProjectPath(path string) bool {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	return len(segments) == 2 && segments[0] == "projects"
}

// serveProject answers the read that tells a project with no binding apart from
// a project that does not exist.
func (a *gitAPI) serveProject(w http.ResponseWriter, r *http.Request) {
	if a.projectReadStatus != 0 {
		writeGitJSON(a.t, w, a.projectReadStatus, map[string]any{"error": "project read failed"})
		return
	}
	if a.projectMissing {
		writeGitJSON(a.t, w, http.StatusNotFound, map[string]any{"error": "project not found"})
		return
	}
	segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	writeGitJSON(a.t, w, http.StatusOK, map[string]any{
		"id":               segments[1],
		"name":             "Storefront",
		"status":           "active",
		"all_regions":      false,
		"selected_regions": []string{"aws-us-east-1"},
		"created_at":       "2026-08-18T00:00:00Z",
	})
}

func (a *gitAPI) serveConnection(w http.ResponseWriter) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// The first read is what the prompt shows; changing the binding only from
	// the second read on models something else repointing the project while
	// that prompt was open.
	a.connectionReads++
	if a.connectionReads > 1 {
		switch {
		case a.connectedAfterRead != "":
			a.connected, a.connectedAfterRead = a.connectedAfterRead, ""
			a.connectedRepoID = otherRepoID
		case a.disconnectAfterRead:
			a.connected, a.disconnectAfterRead = "", false
		case a.rootAfterRead != "":
			a.connectedRoot, a.rootAfterRead = a.rootAfterRead, ""
			a.connectionUpdated = "2026-08-18T00:00:01Z"
		case a.pinAfterRead:
			a.branchPinned, a.pinAfterRead = true, false
		}
	}
	if a.connected == "" {
		writeGitJSON(a.t, w, http.StatusNotFound, map[string]any{"error": "project has no repo connection"})
		return
	}
	writeGitJSON(a.t, w, http.StatusOK, a.connectionNow())
}

// connectionNow is the binding as the platform would report it now.
func (a *gitAPI) connectionNow() map[string]any {
	payload := connectionPayload(a.connected, a.connectedRoot, a.currentRepoID(), a.currentInstallation())
	if a.connectedBranch != "" {
		payload["production_branch"] = a.connectedBranch
	}
	payload["production_branch_follows_default"] = !a.branchPinned
	if a.connectionUpdated != "" {
		payload["updated_at"] = a.connectionUpdated
	}
	return payload
}

// serveProductionBranch changes only the binding's branch, answering 404 for
// a project with none, as the platform does. A branch pins the project to
// it; an empty one follows the repository's default branch, main, again.
func (a *gitAPI) serveProductionBranch(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	require.NoError(a.t, json.NewDecoder(r.Body).Decode(&a.branchBody))

	if a.branchStatus != 0 {
		writeGitJSON(a.t, w, a.branchStatus, map[string]any{"error": a.branchMessage})
		return
	}
	if a.connected == "" {
		writeGitJSON(a.t, w, http.StatusNotFound, map[string]any{"error": "project has no repository connected"})
		return
	}
	a.connectedBranch, _ = a.branchBody["production_branch"].(string)
	a.branchPinned = a.connectedBranch != ""
	a.connectionUpdated = "2026-08-18T00:00:03Z"
	writeGitJSON(a.t, w, http.StatusOK, a.connectionNow())
}

func (a *gitAPI) sentBranchBody() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.branchBody
}

// currentRepoID derives the bound repository's id from its name unless a test
// pinned one: a different name means a different repository, except where a
// test is deliberately modelling a rename.
func (a *gitAPI) currentRepoID() int64 {
	switch {
	case a.connectedRepoID != 0:
		return a.connectedRepoID
	case strings.EqualFold(a.connected, "octo/storefront"):
		return gitRepositoryID
	default:
		return otherRepoID
	}
}

func (a *gitAPI) serveConnect(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	require.NoError(a.t, json.NewDecoder(r.Body).Decode(&a.connectBody))

	// The preferred selector is the numeric id, so resolve it the way the
	// platform would rather than echoing a fixed name: a fake that answers
	// "octo/storefront" whatever it is sent cannot fail a test that binds the
	// wrong repository.
	selector, ok := a.connectBody["repository_id"].(float64)
	require.True(a.t, ok, "the bind must select by repository id")
	full := a.repositoryByID(int64(selector))
	require.NotEmpty(a.t, full, "repository_id %v is not in this fixture", selector)

	a.connected = full
	a.connectedRepoID = repoIDFor(full)
	a.connectedRoot, _ = a.connectBody["root_directory"].(string)
	if id, ok := a.connectBody["installation_id"].(float64); ok {
		a.connectedInstallation = int64(id)
	}
	// A full replace: an omitted branch follows the default, main; any other
	// branch is the project's own choice.
	branch, _ := a.connectBody["production_branch"].(string)
	a.connectedBranch, a.branchPinned = "", false
	if branch != "" && branch != "main" {
		a.connectedBranch, a.branchPinned = branch, true
	}
	writeGitJSON(a.t, w, http.StatusOK, a.connectionNow())
}

// serveRootDirectory changes only the binding's root directory, answering 404
// for a project with none, as the platform does.
func (a *gitAPI) serveRootDirectory(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	require.NoError(a.t, json.NewDecoder(r.Body).Decode(&a.rootBody))

	if a.rootStatus != 0 {
		writeGitJSON(a.t, w, a.rootStatus, map[string]any{"error": a.rootMessage})
		return
	}
	if a.connected == "" {
		writeGitJSON(a.t, w, http.StatusNotFound, map[string]any{"error": "project has no repository connected"})
		return
	}
	a.connectedRoot, _ = a.rootBody["root_directory"].(string)
	a.connectionUpdated = "2026-08-18T00:00:02Z"
	writeGitJSON(a.t, w, http.StatusOK,
		connectionPayload(a.connected, a.connectedRoot, a.currentRepoID(), a.currentInstallation()))
}

func (a *gitAPI) serveDisconnect(w http.ResponseWriter) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.deleted = true
	a.connected = ""
	w.WriteHeader(http.StatusNoContent)
}

func (a *gitAPI) serveDeploySettings(w http.ResponseWriter) {
	if a.deploySettingsStatus != 0 {
		writeGitJSON(a.t, w, a.deploySettingsStatus, map[string]any{"error": "settings unavailable"})
		return
	}
	writeGitJSON(a.t, w, http.StatusOK, a.deploySettings())
}

// serveUpdateDeploySettings replaces every deploy setting with what it was
// sent, as the platform does: a field left out is cleared, not kept, except
// apply_migrations, which keeps its saved value when left out.
func (a *gitAPI) serveUpdateDeploySettings(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	require.NoError(a.t, json.NewDecoder(r.Body).Decode(&a.settingsBody))

	if a.settingsWriteStatus != 0 {
		writeGitJSON(a.t, w, a.settingsWriteStatus, map[string]any{"error": a.settingsWriteMessage})
		return
	}
	a.autoDeploy, _ = a.settingsBody["auto_deploy_enabled"].(bool)
	a.deployFunctions, _ = a.settingsBody["deploy_functions"].(bool)
	a.frontend, _ = a.settingsBody["frontend_name"].(string)
	a.frontendRoot, _ = a.settingsBody["frontend_app_root"].(string)
	if apply, ok := a.settingsBody["apply_migrations"].(bool); ok {
		a.applyMigrations = apply
	}
	writeGitJSON(a.t, w, http.StatusOK, a.deploySettings())
}

func (a *gitAPI) deploySettings() map[string]any {
	settings := map[string]any{
		"auto_deploy_enabled": a.autoDeploy,
		"deploy_functions":    a.deployFunctions,
		"apply_migrations":    a.applyMigrations,
		"updated_at":          "2026-08-18T00:00:00Z",
	}
	if a.frontend != "" {
		settings["frontend_name"] = a.frontend
	}
	if a.frontendRoot != "" {
		settings["frontend_app_root"] = a.frontendRoot
	}
	return settings
}

func (a *gitAPI) serveSourceState(w http.ResponseWriter) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sourceStatus != 0 {
		writeGitJSON(a.t, w, a.sourceStatus, map[string]any{"error": "Source export is not available in this environment."})
		return
	}
	writeGitJSON(a.t, w, http.StatusOK, a.sourceState())
}

func (a *gitAPI) sourceState() map[string]any {
	mode := a.sourceMode
	if mode == "" {
		mode = "platform"
	}
	state := map[string]any{
		"mode":                  mode,
		"transition_started_at": nil,
		"exported_at":           nil,
		"handed_over_at":        nil,
	}
	if mode != "platform" {
		state["transition_started_at"] = "2026-08-25T09:14:02Z"
	}
	if a.sourceExportedAt != "" {
		state["exported_at"] = a.sourceExportedAt
	}
	return state
}

// serveExport refuses a branch other than the configured one, as the platform
// does, so a test sending the wrong branch fails rather than passing.
func (a *gitAPI) serveExport(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.exports++
	require.NoError(a.t, json.NewDecoder(r.Body).Decode(&a.exportBody))

	if a.exportStatus != 0 {
		writeGitJSON(a.t, w, a.exportStatus, map[string]any{"error": a.exportMessage})
		return
	}
	branch := a.connectedBranch
	if branch == "" {
		branch = "main"
	}
	if a.exportBody["production_branch"] != branch {
		writeGitJSON(a.t, w, http.StatusConflict, map[string]any{
			"error": "The production branch changed before export started. Review the current branch and confirm export again.",
		})
		return
	}
	a.sourceMode = "git_exporting"
	result := a.exportResult
	if result == nil {
		result = map[string]any{
			"repo_full_name": a.connected,
			"branch":         branch,
			"commit_sha":     "6f2b1c9a4e8d3f7b0a5c2e9d1f4b8a6c3e7d0b25",
			"file_count":     12,
			"skipped":        []any{},
			"omitted":        []any{},
		}
	}
	writeGitJSON(a.t, w, http.StatusCreated, result)
}

func (a *gitAPI) serveCancelExport(w http.ResponseWriter) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancels++
	if a.cancelStatus != 0 {
		writeGitJSON(a.t, w, a.cancelStatus, map[string]any{"error": a.cancelMessage})
		return
	}
	a.sourceMode = "platform"
	if a.cancelConsumes {
		a.sourceExportedAt = "2026-08-25T09:20:00Z"
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *gitAPI) sentExportBody() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.exportBody
}

func (a *gitAPI) exportCalls() (exports, cancels int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.exports, a.cancels
}

// serveStartRun records a deployment run of the production branch head,
// answering 404 for a project with no repository, as the binding routes do.
func (a *gitAPI) serveStartRun(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.runStarts++
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
		a.runBody = body
	}
	switch {
	case a.runRouteMissing:
		http.NotFound(w, r)
		return
	case a.runStatus != 0:
		if a.runRetryAfter != "" {
			w.Header().Set("Retry-After", a.runRetryAfter)
		}
		payload := map[string]any{"error": a.runMessage}
		if a.runCode != "" {
			payload["code"] = a.runCode
		}
		writeGitJSON(a.t, w, a.runStatus, payload)
		return
	case a.projectMissing:
		writeGitJSON(a.t, w, http.StatusNotFound, map[string]any{"error": "project not found"})
		return
	case a.connected == "":
		writeGitJSON(a.t, w, http.StatusNotFound, map[string]any{
			"error": "This project has no repository connected.", "code": "git_connection_not_found",
		})
		return
	}
	writeGitJSON(a.t, w, http.StatusAccepted, a.runAt(0))
}

func (a *gitAPI) serveRun(w http.ResponseWriter) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.runReads++
	if a.runReadStatus != 0 && (a.runReadFailures == 0 || a.runReads <= a.runReadFailures) {
		writeGitJSON(a.t, w, a.runReadStatus, map[string]any{"error": "run read failed"})
		return
	}
	writeGitJSON(a.t, w, http.StatusOK, a.runAt(a.runReads))
}

func (a *gitAPI) serveMigrationRun(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
	run, ok := a.migrationRuns[id]
	if !ok {
		writeGitJSON(a.t, w, http.StatusNotFound, map[string]any{"error": "migration run not found"})
		return
	}
	writeGitJSON(a.t, w, http.StatusOK, run)
}

// runAt is the run as the read numbered step reports it.
func (a *gitAPI) runAt(step int) map[string]any {
	run := map[string]any{
		"id":               gitRunID,
		"status":           "pending",
		"branch":           "main",
		"commit_sha":       "6f2b1c9a4e8d3f7b0a5c2e9d1f4b8a6c3e7d0b25",
		"apply_migrations": false,
		"skip_unchanged":   true,
		"migration_runs":   []any{},
		"created_at":       "2026-12-01T00:00:00Z",
	}
	if len(a.runSteps) > 0 {
		maps.Copy(run, a.runSteps[min(step, len(a.runSteps)-1)])
	}
	return run
}

func (a *gitAPI) sentRunBody() (body map[string]any, starts, reads int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.runBody, a.runStarts, a.runReads
}

func (a *gitAPI) sentSettingsBody() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settingsBody
}

func (a *gitAPI) sentConnectBody() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.connectBody
}

func (a *gitAPI) sentRootBody() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.rootBody
}

func (a *gitAPI) accountRouteReads() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.accountReads
}

func (a *gitAPI) disconnectCalled() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.deleted
}

func connectionPayload(fullName, rootDirectory string, repoID, installationID int64) map[string]any {
	return map[string]any{
		"repo_installation_id": installationID,
		"repo_id":              repoID,
		"repo_full_name":       fullName,
		"root_directory":       rootDirectory,
		"production_branch":    "main",
		"updated_at":           "2026-08-18T00:00:00Z",
		// A binding follows the repository's default branch until the project
		// pins one.
		"production_branch_follows_default": true,
	}
}

func githubConnection(id, login string) map[string]any {
	return map[string]any{
		"id":                    id,
		"provider":              "github",
		"provider_user_id":      "1",
		"provider_login":        login,
		"status":                "active",
		"last_authenticated_at": "2026-08-18T00:00:00Z",
		"created_at":            "2026-08-18T00:00:00Z",
		"updated_at":            "2026-08-18T00:00:00Z",
	}
}

func installation(id int64, login, accountType, selection string) map[string]any {
	return map[string]any{
		"id":                   id,
		"account_login":        login,
		"account_type":         accountType,
		"repository_selection": selection,
	}
}

func repository(fullName string) map[string]any {
	return map[string]any{
		"id":             repoIDFor(fullName),
		"full_name":      fullName,
		"default_branch": "main",
		"private":        true,
	}
}

// repoIDFor gives every repository in a fixture a distinct id.
//
// One shared id let a test assert "Connected octo/storefront" while the command
// had sent the id of a different repository, because serveConnect echoed a fixed
// name back regardless of the selector. The wrong-repository tests then passed
// only because the decoy was absent from the fixture, so resolving it failed —
// which is not the same as asserting the right one was chosen, and it is the
// failure class this whole feature is about.
func repoIDFor(fullName string) int64 {
	if strings.EqualFold(fullName, "octo/storefront") {
		return gitRepositoryID // the primary, so existing assertions still name it
	}
	id := int64(1)
	for _, b := range []byte(strings.ToLower(fullName)) {
		id = id*31 + int64(b)
	}
	return gitRepositoryID + 1 + id%100000
}

// repositoryByID reverses the selector the way the platform does, so the fake
// reports the repository it was actually asked to bind.
func (a *gitAPI) repositoryByID(id int64) string {
	for _, repositories := range a.reposByInstallation {
		for _, candidate := range repositories {
			if full, ok := candidate["full_name"].(string); ok && repoIDFor(full) == id {
				return full
			}
		}
	}
	return ""
}

func writeGitJSON(t *testing.T, w http.ResponseWriter, status int, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	require.NoError(t, json.NewEncoder(w).Encode(value))
}

// tickNow is a ticker that is always ready, so a wait polls again at once.
type tickNow struct{}

func (tickNow) C() <-chan time.Time {
	ch := make(chan time.Time, 1)
	ch <- time.Now()
	return ch
}

func (tickNow) Reset(time.Duration) {}

func (tickNow) Stop() {}

// firedTimer is a timer that has already fired.
type firedTimer struct{}

func (firedTimer) C() <-chan time.Time {
	ch := make(chan time.Time, 1)
	ch <- time.Now()
	return ch
}

func (firedTimer) Stop() {}
