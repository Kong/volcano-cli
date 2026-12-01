package git

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/Kong/volcano-cli/internal/apiclient"
	"github.com/Kong/volcano-cli/internal/gitconnect"
	"github.com/Kong/volcano-cli/internal/output"
	cliruntime "github.com/Kong/volcano-cli/internal/runtime"
	"github.com/Kong/volcano-cli/internal/theme"
)

type deployOptions struct {
	deps       cliruntime.Deps
	out        io.Writer
	force      bool
	wait       bool
	jsonOutput bool
}

func newDeploy(deps cliruntime.Deps) *cobra.Command {
	var force, noWait, jsonOutput bool
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Deploy the head of the production branch now, as a push would",
		Long: fmt.Sprintf(`Deploy the latest commit on the connected repository's production branch now,
the way a push to it would, without pushing. Use it after connecting a
repository that already has commits, or to deploy again what is already there.

The run follows the project's deploy settings, as a push does: see '%s'.
A function or frontend whose content has not changed since its current
deployment stays on it, unless the project turned that off. Pass --force to
deploy every configured function and frontend anyway.

The command waits for the run to end and exits non-zero unless it succeeded.
With --no-wait it returns once the run is recorded.

This works with a project access token, so CI or an agent can run it. The
project needs a connected repository first: see '%s'.`,
			cliruntime.CommandPath(deps, "git status"),
			cliruntime.CommandPath(deps, "git connect")),
		Example: "  volcano git deploy\n  volcano git deploy --force\n  volcano git deploy --no-wait --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runDeploy(cmd.Context(), deployOptions{
				deps:       deps,
				out:        cmd.OutOrStdout(),
				force:      force,
				wait:       !noWait,
				jsonOutput: jsonOutput,
			})
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Deploy every configured function and frontend, even if unchanged")
	cmd.Flags().BoolVar(&noWait, "no-wait", false, "Return once the run is recorded")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Emit the run as machine-readable JSON")
	return cmd
}

func runDeploy(ctx context.Context, opts deployOptions) error {
	service := gitconnect.NewService(opts.deps)
	progress := opts.out
	if opts.jsonOutput {
		progress = io.Discard
	}
	on := theme.On(progress)

	run, err := service.StartDeployRun(ctx, opts.force)
	if err != nil {
		return guide(opts.deps, err)
	}
	fmt.Fprintf(progress, "Started deployment run %s of %s at %s\n", run.Id, run.Branch, shortSHA(run.CommitSha))
	switch {
	case opts.force:
		output.Note(progress, "--force: every configured function and frontend deploys, changed or not.")
	case run.SkipUnchanged:
		output.Note(progress, "Functions and frontends that have not changed stay on their current deployment. Pass --force to deploy them all.")
	}

	if opts.wait {
		ended, err := service.WaitDeployRun(ctx, run, func(latest *apiclient.GitDeploymentRun) {
			fmt.Fprintf(progress, "  %s\n", theme.Status(string(latest.Status), on))
		})
		if err != nil {
			return writeRun(opts, ended, fmt.Errorf("stopped waiting for deployment run %s, which carries on: %w", run.Id, err))
		}
		run = ended
	}
	return writeRun(opts, run, deployRunOutcome(opts.deps, progress, run, opts.wait))
}

// writeRun emits the run as JSON when asked, then returns err, so a script
// gets the run it can follow even when the command fails.
func writeRun(opts deployOptions, run *apiclient.GitDeploymentRun, err error) error {
	if opts.jsonOutput && run != nil {
		if writeErr := output.JSON(opts.out, run); writeErr != nil {
			return errors.Join(err, writeErr)
		}
	}
	return err
}

// deployRunOutcome prints how the run ended and returns an error unless it
// succeeded, or was not waited for.
func deployRunOutcome(deps cliruntime.Deps, w io.Writer, run *apiclient.GitDeploymentRun, waited bool) error {
	if !waited {
		on := theme.On(w)
		fmt.Fprintf(w, "%s%s\n", theme.Dim("See what it deploys with: ", on),
			theme.Command(cliruntime.CommandPath(deps, "deployments list"), on))
		return nil
	}
	code, message := "unknown", "the run reported no reason"
	if run.Error != nil {
		code, message = run.Error.Code, theme.StripControl(run.Error.Message)
	}
	switch run.Status {
	case apiclient.GitDeploymentRunStatusSucceeded:
		output.Success(w, "Deployment run %s succeeded", run.Id)
		return nil
	case apiclient.GitDeploymentRunStatusSkipped:
		return withRunHint(deps, code,
			fmt.Errorf("deployment run %s deployed nothing (%s): %s", run.Id, code, message))
	case apiclient.GitDeploymentRunStatusSuperseded:
		return fmt.Errorf("deployment run %s did not deploy: a newer push replaced it before it started", run.Id)
	default:
		// failed, and any status this CLI does not know, which the contract
		// says to treat as a failure.
		return fmt.Errorf("deployment run %s %s (%s): %s", run.Id, run.Status, code, message)
	}
}

// withRunHint names the command that fixes a run skipped for a reason the
// project's own settings decide.
func withRunHint(deps cliruntime.Deps, code string, err error) error {
	switch code {
	case "auto_deploy_disabled":
		return fmt.Errorf("%w\nTurn it on with '%s'", err, cliruntime.CommandPath(deps, "git auto-deploy on"))
	case "nothing_to_deploy":
		return fmt.Errorf("%w\nSee what a push deploys with '%s'", err, cliruntime.CommandPath(deps, "git status"))
	default:
		return err
	}
}

func shortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
