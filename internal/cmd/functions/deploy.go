package functions

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Kong/volcano-cli/internal/apiclient"
	"github.com/Kong/volcano-cli/internal/archive"
	"github.com/Kong/volcano-cli/internal/cmd/cmdutil"
	"github.com/Kong/volcano-cli/internal/deploycommit"
	clifunction "github.com/Kong/volcano-cli/internal/function"
	"github.com/Kong/volcano-cli/internal/output"
	"github.com/Kong/volcano-cli/internal/projectconfig"
	cliruntime "github.com/Kong/volcano-cli/internal/runtime"
)

const deployBatchSize = 100

type deployOptions struct {
	deps     cliruntime.Deps
	file     string
	all      bool
	batchAll bool
	// manifest names the volcano-config.yaml to read; empty uses the default
	// lookup.
	manifest string
	// durableFollows drops the hint to deploy the skipped durable functions,
	// for a caller that deploys them next.
	durableFollows bool
	// configFollows reports a visibility the manifest declares as applied by
	// the caller's config step instead of pointing at config deploy.
	configFollows bool
	out           io.Writer
	errOut        io.Writer
}

// DeployAllOptions configures DeployAll.
type DeployAllOptions struct {
	// ManifestPath names the volcano-config.yaml that declares function kinds
	// and variable scopes. Empty uses the default lookup.
	ManifestPath string
	// Batch uploads up to 100 functions per request, as the cloud command does.
	Batch bool
	// DurableFollows is set by a caller that deploys the durable functions
	// itself, so the output does not tell the user to.
	DurableFollows bool
	// ConfigFollows is set by a caller that applies volcano-config.yaml after
	// the deploy, so the output does not tell the user to.
	ConfigFollows bool
	// Out and ErrOut are required.
	Out    io.Writer
	ErrOut io.Writer
}

// DeployAll deploys every standard function in volcano/functions, as
// "functions deploy --all" does, and returns the functions whose deployment
// started. On error it still returns the ones started before the failure.
func DeployAll(ctx context.Context, deps cliruntime.Deps, opts DeployAllOptions) ([]apiclient.Function, error) {
	return deploy(ctx, deployOptions{
		deps:           deps,
		all:            true,
		batchAll:       opts.Batch,
		manifest:       opts.ManifestPath,
		durableFollows: opts.DurableFollows,
		configFollows:  opts.ConfigFollows,
		out:            opts.Out,
		errOut:         opts.ErrOut,
	})
}

func newDeploy(deps cliruntime.Deps, batchAll bool) *cobra.Command {
	var file string
	var all bool
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Deploy functions",
		Long: fmt.Sprintf(`Deploy functions from the volcano/functions directory.

Usage:
  %s
  %s
  %s
  %s

The CLI scans volcano/functions, detects the runtime from source file extensions,
packages source with dependency manifests and shared libraries, and uploads the
archive to Volcano. TypeScript handlers (.ts, .mts, .cts and .tsx) upload as
source, and Volcano compiles them. Cloud deploy-all uploads are split into
batches of up to 100 functions; local deploy-all uploads each function
individually.`,
			cliruntime.CommandPath(deps, "functions deploy --all"),
			cliruntime.CommandPath(deps, "functions deploy -a"),
			cliruntime.CommandPath(deps, "functions deploy -f get-notes"),
			cliruntime.CommandPath(deps, "functions deploy -f volcano/functions/get-notes.js")),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runDeploy(cmd.Context(), deployOptions{
				deps:     deps,
				file:     strings.TrimSpace(file),
				all:      all,
				batchAll: batchAll,
				out:      cmd.OutOrStdout(),
				errOut:   cmd.ErrOrStderr(),
			})
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "Deploy a specific function by name or path")
	cmd.Flags().BoolVarP(&all, "all", "a", false, "Deploy all functions")
	return cmd
}

func runDeploy(ctx context.Context, opts deployOptions) error {
	_, err := deploy(ctx, opts)
	return err
}

func deploy(ctx context.Context, opts deployOptions) ([]apiclient.Function, error) {
	if opts.all && opts.file != "" {
		return nil, errors.New("cannot use --all and --file together")
	}
	if !opts.all && opts.file == "" {
		return nil, errors.New("specify either --all to deploy all functions or --file/-f to deploy a specific function")
	}

	service := clifunction.NewService(opts.deps)
	runtimeCatalog, err := service.RuntimeCatalog(ctx)
	if err != nil {
		return nil, err
	}
	baseDir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current directory: %w", err)
	}

	fmt.Fprintln(opts.out, "\nScanning volcano/functions/...")
	allSources, err := clifunction.ScanSources(baseDir, runtimeCatalog)
	if err != nil {
		return nil, fmt.Errorf("failed to scan functions: %w", err)
	}
	if skipped := clifunction.DirectoriesWithoutEntry(baseDir, runtimeCatalog); len(skipped) > 0 {
		entries := joinOr(runtimeCatalog.DirectoryEntryNames())
		for _, name := range skipped {
			output.Warning(opts.errOut, "volcano/functions/%s has no %s at its top, so it is not deployed", name, entries)
		}
	}
	if len(allSources) == 0 {
		if !opts.all {
			return nil, fmt.Errorf("function %q not found in volcano/functions/", opts.file)
		}
		fmt.Fprintln(opts.out, "No functions found in volcano/functions/")
		fmt.Fprintln(opts.out, "\nMake sure your functions are in the volcano/functions/ directory")
		return nil, nil
	}

	// Read before anything is packaged or uploaded. An existing but unreadable
	// manifest aborts here rather than deploying with its scope declarations
	// silently dropped, or its durable functions mistaken for standard ones.
	manifest, err := projectconfig.ReadFunctionDeployManifest(opts.manifest)
	if err != nil {
		return nil, err
	}
	for _, warning := range manifest.Deprecations {
		output.Warning(opts.errOut, "%s", warning)
	}

	var sources []clifunction.SourceInfo
	if !opts.all {
		if source, found := clifunction.FindTarget(allSources, opts.file, baseDir); found {
			sources = append(sources, source)
		}
		if len(sources) == 0 {
			return nil, fmt.Errorf("function %q not found in volcano/functions/\navailable functions: %s", opts.file, clifunction.FormatSourceNames(allSources))
		}
		if manifest.DurableNames[sources[0].Name] {
			return nil, fmt.Errorf("%q is declared durable in %s; deploy it with %q",
				sources[0].Name, manifest.Name, cliruntime.CommandPath(opts.deps, "durable deploy -f "+sources[0].Name))
		}
		fmt.Fprintf(opts.out, "Deploying function: %s\n", sources[0].Name)
	} else {
		durableDeploy := cliruntime.CommandPath(opts.deps, "durable deploy --all")
		if opts.durableFollows {
			durableDeploy = ""
		}
		sources = excludeDurable(allSources, manifest, durableDeploy, opts.out)
		if len(sources) == 0 {
			fmt.Fprintln(opts.out, "No standard functions found in volcano/functions/")
			return nil, nil
		}
		fmt.Fprintf(opts.out, "Found %d function(s)\n", len(sources))
	}

	commits := deploycommit.Detect(ctx, opts.deps, baseDir)
	prepare := func(pkg *clifunction.Package) {
		applyVariableDeclaration(pkg, manifest.Declarations)
		pkg.SetCommit(ctx, commits, manifest.Paths)
	}
	report := newDeployReport(ctx, opts, service, manifest.Visibility)
	if opts.all {
		err = runDeployAll(ctx, opts.out, service, baseDir, sources, opts.batchAll, prepare, report)
	} else {
		err = runDeployOne(ctx, opts.out, service, baseDir, sources[0], prepare, report)
	}
	report.finish(opts.out, opts.errOut)
	return report.started, err
}

// deployReport notes which deployed functions are new, so the output can say
// that they start private. Functions that already existed keep the level their
// owner chose and need no reminder.
type deployReport struct {
	hint       cmdutil.PrivateHint
	get        string
	existing   map[string]bool
	newPrivate []string
	// unreported are new functions whose response had no visibility.
	unreported []string
	started    []apiclient.Function
}

// newDeployReport lists the project's functions before anything is uploaded.
// The deploy responses do not say whether a function was created, and a hint
// that cannot tell new from existing would nag about every private function on
// every deploy, so a failed listing drops the hint rather than the deploy.
func newDeployReport(
	ctx context.Context, opts deployOptions, service clifunction.Service, declared map[string]string,
) *deployReport {
	report := &deployReport{hint: cmdutil.PrivateHint{
		Summary:     "New functions are private: only service keys and schedulers can invoke them.",
		Instruction: "To let your project's signed-in users call one, run:",
		Open: func(name string) string {
			return cliruntime.CommandPath(opts.deps, "functions update "+name+" --visibility authenticated")
		},
		ConfigDeploy:  cliruntime.CommandPath(opts.deps, "config deploy"),
		Declared:      declared,
		ConfigFollows: opts.configFollows,
	}, get: cliruntime.CommandPath(opts.deps, "functions get NAME")}
	if existing, err := service.Names(ctx); err == nil {
		report.existing = existing
	}
	return report
}

func (r *deployReport) deployed(out io.Writer, fn apiclient.Function) {
	r.started = append(r.started, fn)
	if r.existing == nil || r.existing[fn.Name] {
		fmt.Fprintf(out, "  Deployed %s\n", fn.Name)
		return
	}
	if fn.Visibility == "" {
		fmt.Fprintf(out, "  Deployed %s (new)\n", fn.Name)
		r.unreported = append(r.unreported, fn.Name)
		return
	}
	fmt.Fprintf(out, "  Deployed %s (new, visibility %s)\n", fn.Name, fn.Visibility)
	if fn.Visibility == apiclient.FunctionVisibilityPrivate {
		r.newPrivate = append(r.newPrivate, fn.Name)
	}
}

func (r *deployReport) finish(out, errOut io.Writer) {
	if len(r.unreported) > 0 {
		output.Warning(errOut, "%s, so it reported no visibility for %s; check who can invoke them with %s",
			cmdutil.VisibilityLevelsUnsupported, strings.Join(r.unreported, ", "), r.get)
	}
	r.hint.Print(out, r.newPrivate)
}

func excludeDurable(
	sources []clifunction.SourceInfo, manifest projectconfig.FunctionDeployManifest, durableDeploy string, out io.Writer,
) []clifunction.SourceInfo {
	if len(manifest.DurableNames) == 0 {
		return sources
	}

	kept := make([]clifunction.SourceInfo, 0, len(sources))
	var skipped []string
	for _, source := range sources {
		if manifest.DurableNames[source.Name] {
			skipped = append(skipped, source.Name)
			continue
		}
		kept = append(kept, source)
	}
	if len(skipped) > 0 {
		fmt.Fprintf(out, "Skipping %d durable function(s) declared in %s: %s\n",
			len(skipped), manifest.Name, strings.Join(skipped, ", "))
		if durableDeploy != "" {
			fmt.Fprintf(out, "Deploy them with %q\n", durableDeploy)
		}
	}
	return kept
}

// applyVariableDeclaration attaches the manifest declaration for pkg, if the
// manifest declared one. Without a matching entry both fields stay nil and
// deploy sends neither, leaving the function's stored scope unchanged.
func applyVariableDeclaration(pkg *clifunction.Package, declarations map[string]projectconfig.FunctionVariableDeclaration) {
	declaration, ok := declarations[pkg.Name]
	if !ok {
		return
	}
	pkg.VariableScope = declaration.VariableScope
	pkg.Variables = declaration.Variables
}

// prepareFunc adds what the manifest and the checkout say about a package
// before it is uploaded.
type prepareFunc func(*clifunction.Package)

func runDeployOne(
	ctx context.Context, out io.Writer, service clifunction.Service, baseDir string, source clifunction.SourceInfo,
	prepare prepareFunc, report *deployReport,
) error {
	fmt.Fprintf(out, "\n[1/1] Deploying %s...\n", source.Name)
	printSourceSummary(out, source)
	pkg, err := clifunction.PackageSource(source, baseDir)
	if err != nil {
		return fmt.Errorf("failed to package function %s: %w", source.Name, err)
	}
	fmt.Fprintf(out, "  Archive size: %s\n", archive.FormatSize(pkg.Size))
	prepare(pkg)

	deployed, err := service.DeployPackage(ctx, *pkg)
	if err != nil {
		return err
	}
	output.Success(out, "Function '%s' deployment started (%s): %s", deployed.Name, deployRuntimeValue(deployed.Runtime), archive.FormatSize(pkg.Size))
	report.deployed(out, *deployed)
	fmt.Fprintln(out)
	output.Success(out, "1/1 functions deployment started")
	return nil
}

func runDeployAll(
	ctx context.Context, out io.Writer, service clifunction.Service, baseDir string, sources []clifunction.SourceInfo,
	batch bool, prepare prepareFunc, report *deployReport,
) error {
	packages := make([]clifunction.Package, 0, len(sources))
	var totalSize int64
	for i, source := range sources {
		fmt.Fprintf(out, "\n[%d/%d] Packaging %s...\n", i+1, len(sources), source.Name)
		printSourceSummary(out, source)
		pkg, err := clifunction.PackageSource(source, baseDir)
		if err != nil {
			return fmt.Errorf("failed to package function %s: %w", source.Name, err)
		}
		fmt.Fprintf(out, "  Archive size: %s\n", archive.FormatSize(pkg.Size))
		prepare(pkg)
		totalSize += pkg.Size
		packages = append(packages, *pkg)
	}

	fmt.Fprintf(out, "\nTotal upload size: %s\n", archive.FormatSize(totalSize))
	if !batch {
		return runDeployAllIndividually(ctx, out, service, packages, report)
	}

	totalStarted := 0
	totalFailed := 0
	batchCount := 0
	for start := 0; start < len(packages); start += deployBatchSize {
		end := min(start+deployBatchSize, len(packages))
		fmt.Fprintf(out, "\nUploading batch %d-%d of %d...\n", start+1, end, len(packages))
		resp, err := service.DeployPackageBatch(ctx, packages[start:end])
		if err != nil {
			return fmt.Errorf("failed to deploy functions batch %d-%d: %w", start+1, end, err)
		}
		batchCount++
		for _, fn := range resp.Data {
			report.deployed(out, fn)
		}
		failures := batchFailures(resp)
		for _, failure := range failures {
			fmt.Fprintf(out, "  ✗ Failed %s: %s\n", failure.Name, failure.Error)
		}
		totalStarted += len(resp.Data)
		totalFailed += len(failures)
	}

	if totalStarted == 0 && totalFailed > 0 {
		return fmt.Errorf("0/%d functions deployment started", len(sources))
	}
	if totalFailed > 0 {
		message := fmt.Sprintf("%d/%d functions deployment started across %d batch(es); %d failed before workflow start", totalStarted, len(sources), batchCount, totalFailed)
		fmt.Fprintf(out, "Warning: %s\n", message)
		return errors.New(message)
	}
	output.Success(out, "%d/%d functions deployment started across %d batch(es)", totalStarted, len(sources), batchCount)
	return nil
}

func runDeployAllIndividually(
	ctx context.Context, out io.Writer, service clifunction.Service, packages []clifunction.Package, report *deployReport,
) error {
	totalStarted := 0
	for i, pkg := range packages {
		fmt.Fprintf(out, "\nUploading %s (%d/%d)...\n", pkg.Name, i+1, len(packages))
		deployed, err := service.DeployPackage(ctx, pkg)
		if err != nil {
			return fmt.Errorf("failed to deploy function %s: %w", pkg.Name, err)
		}
		report.deployed(out, *deployed)
		totalStarted++
	}

	fmt.Fprintln(out)
	output.Success(out, "%d/%d functions deployment started", totalStarted, len(packages))
	return nil
}

func printSourceSummary(out io.Writer, source clifunction.SourceInfo) {
	detectedFrom := filepath.Ext(source.Path)
	if source.IsDir {
		detectedFrom = filepath.Base(source.Path)
	}
	fmt.Fprintf(out, "  Runtime: %s (detected from %s)\n", source.Runtime.Name, detectedFrom)
	fmt.Fprintf(out, "  Function code: %s\n", source.Path)
}

func batchFailures(resp *apiclient.BatchFunctionDeployResponse) []apiclient.BatchFunctionDeployFailure {
	if resp == nil || resp.Failed == nil {
		return nil
	}
	return *resp.Failed
}

func deployRuntimeValue(value *string) string {
	if value == nil {
		return "-"
	}
	if runtime := strings.TrimSpace(*value); runtime != "" {
		return runtime
	}
	return "-"
}

// joinOr lists names as a sentence does, such as "a, b or c".
func joinOr(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}
