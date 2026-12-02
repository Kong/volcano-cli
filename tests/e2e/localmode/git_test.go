package localmode

import (
	"strings"
	"testing"
)

// requireLocalModeLeavesGitToTheCloud points the git subcommands that list
// repositories or change a connected repository's settings at the local stack
// and checks each says why it cannot work there: the local stack has no GitHub
// App, so there are no repositories to list, and none can be connected for a
// root directory, a production branch or a deploy setting to belong to. Source
// export says so too: local mode stores no source to export.
func requireLocalModeLeavesGitToTheCloud(t *testing.T, binary string, env []string, dir string) {
	t.Helper()
	info := fetchVolcanoLocalModeE2EInfo(t, env)
	local := append(append([]string{}, env...),
		"VOLCANO_API_URL="+info.APIURL,
		"VOLCANO_TOKEN="+info.UserToken,
		"VOLCANO_PROJECT_ID="+info.ProjectID,
	)

	for _, args := range [][]string{
		{"git", "repos"},
		{"git", "root-directory", "apps/web"},
		{"git", "production-branch", "release"},
		{"git", "auto-deploy", "on"},
		{"git", "functions", "on"},
		{"git", "migrations", "on", "--yes"},
		{"git", "frontend", "web", "--root", "apps/web"},
	} {
		output, err := runVolcanoLocalModeE2EAllowFailure(t, binary, local, dir, args...)
		if err == nil {
			t.Fatalf("expected volcano %s to fail against the local stack\n%s", strings.Join(args, " "), output)
		}
		requireContains(t, output, "git provider integration is not configured on this API")
		requireContains(t, output, "If this is local mode, that is expected")
		requireNotContains(t, output, "Connect one with")
	}

	// Without the Git deploy worker the local stack deploys nothing from Git,
	// so an on-demand run is refused as unavailable rather than unconnected.
	// A local image older than on-demand runs has no route for it at all.
	output, err := runVolcanoLocalModeE2EAllowFailure(t, binary, local, dir, "git", "deploy")
	if err == nil {
		t.Fatalf("expected volcano git deploy to fail against the local stack\n%s", output)
	}
	if !strings.Contains(output, "this Volcano API does not offer on-demand Git deployment runs yet") {
		requireContains(t, output, "this Volcano API cannot start a Git deployment run")
		requireContains(t, output, "If this is local mode, that is expected")
	}
	requireNotContains(t, output, "Connect one with")

	for _, args := range [][]string{
		{"git", "export", "--yes"},
		{"git", "export", "cancel", "--yes"},
	} {
		output, err := runVolcanoLocalModeE2EAllowFailure(t, binary, local, dir, args...)
		if err == nil {
			t.Fatalf("expected volcano %s to fail against the local stack\n%s", strings.Join(args, " "), output)
		}
		requireContains(t, output, "source export is not available on this API")
		requireContains(t, output, "If this is local mode, that is expected")
	}
}
