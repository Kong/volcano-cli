package git

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Kong/volcano-cli/internal/apiclient"
	clidatabase "github.com/Kong/volcano-cli/internal/database"
	"github.com/Kong/volcano-cli/internal/output"
	cliruntime "github.com/Kong/volcano-cli/internal/runtime"
	"github.com/Kong/volcano-cli/internal/theme"
)

// migrationFailedCode is the deployment run error a failed migration run
// causes. Nothing from the push deployed.
const migrationFailedCode = "migration_failed"

// reportMigrationFailures prints each migration run of a deployment run that
// failed, with the file that failed and its error, and returns what to do
// next, or "" when no failed migration run could be read. The deployment
// run's own message names the files only: the database's message can quote
// the file or its data, so it is printed here, never put in the error.
//
// It reads each migration run the deployment run lists, so it works with any
// API that lists them.
func reportMigrationFailures(ctx context.Context, deps cliruntime.Deps, w io.Writer, run *apiclient.GitDeploymentRun) string {
	service := clidatabase.NewService(deps)
	var hints []string
	for _, started := range run.MigrationRuns {
		database := started.Database.Name
		migrationRun, err := service.MigrationRun(ctx, database, started.Id)
		if err != nil {
			output.Warning(w, "Could not read migration run %s of database %s: %v", started.Id, theme.StripControl(database), err)
			hints = append(hints, fmt.Sprintf("See it with '%s'", migrationRunsGet(deps, started)))
			continue
		}
		if migrationRun.Status != apiclient.DatabaseMigrationRunStatusFailed {
			continue
		}
		printFailedMigrationRun(w, migrationRun)
		hints = append(hints, migrationRunHint(deps, started, migrationRun))
	}
	slices.Sort(hints)
	hints = slices.Compact(hints)
	if len(hints) == 0 {
		return ""
	}
	return strings.Join(hints, "\n")
}

func printFailedMigrationRun(w io.Writer, run *apiclient.DatabaseMigrationRun) {
	on := theme.On(w)
	fmt.Fprintln(w)
	code, message := "unknown", "the run reported no reason"
	if run.Error != nil {
		code, message = string(run.Error.Code), theme.StripControl(run.Error.Message)
	}
	fmt.Fprintf(w, "%s\n", theme.Fail(fmt.Sprintf("Database %s: migration run %s failed in %s (%s): %s",
		theme.StripControl(run.Database.Name), run.Id, theme.StripControl(string(run.Phase)),
		theme.StripControl(code), message), on))
	if run.Files != nil {
		output.MigrationRunFiles(w, *run.Files)
	}
}

// migrationRunHint says how to recover from a failed migration run of a push.
// The files come from the repository, so the fix is a push, never a run of
// the files from this machine.
func migrationRunHint(deps cliruntime.Deps, started apiclient.GitDeploymentMigrationRun, run *apiclient.DatabaseMigrationRun) string {
	code := ""
	if run.Error != nil {
		code = string(run.Error.Code)
	}
	switch code {
	case string(apiclient.ChecksumMismatch):
		return "An applied file's content changed. Put its recorded content back in the repository, " +
			"make the change in a new file, and push again"
	case string(apiclient.HistoryMissing):
		// Only the files the database already reflects: a push that met a
		// lost history usually carries new files, which must still run.
		return fmt.Sprintf("Database %s lost its migration history. Record exactly the files that were already applied with '%s', then push again",
			theme.StripControl(started.Database.Name),
			cliruntime.CommandPath(deps, "cloud databases migration baseline -d "+cliruntime.ShellQuote(started.Database.Name)+" -f <file>"))
	case string(apiclient.MigrationFailed), string(apiclient.InvalidFile):
		return fmt.Sprintf("Fix the file and push again: the next run applies only the files the database's history does not record. "+
			"See the whole run with '%s'", migrationRunsGet(deps, started))
	default:
		// No file is at fault, such as a lock or an unreachable database:
		// the run says why.
		return fmt.Sprintf("See the whole run with '%s'", migrationRunsGet(deps, started))
	}
}

// migrationRunsGet is the command that shows a push's migration run. A push
// applies migrations to the cloud project's databases, so it is the cloud
// command: the top-level databases commands run against the local server.
func migrationRunsGet(deps cliruntime.Deps, started apiclient.GitDeploymentMigrationRun) string {
	return cliruntime.CommandPath(deps, "cloud databases migration runs get "+started.Id.String()+
		" -d "+cliruntime.ShellQuote(started.Database.Name))
}
