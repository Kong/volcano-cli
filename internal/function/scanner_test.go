package function

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Kong/volcano-cli/internal/apiclient"
)

func TestRuntimeCatalogFromOptions(t *testing.T) {
	catalog := RuntimeCatalogFromOptions([]apiclient.FunctionRuntimeOption{
		testRuntimeOption("nodejs24.x", "nodejs", true, []string{".js", ".mjs"}, "index.js", "handler", []string{"package.json"}),
		testRuntimeOption("python3.12", "python", true, []string{".py"}, "main.py", "handler", []string{"requirements.txt"}),
		testRuntimeOption("ruby3.4", "ruby", true, []string{".rb"}, "main.rb", "handler", []string{"Gemfile", "Gemfile.lock"}),
		testRuntimeOption("nodejs22.x", "nodejs", false, []string{".js", ".mjs"}, "index.js", "handler", []string{"package.json"}),
	})

	runtime, ok := catalog.runtimeForFile("hello.py")
	require.True(t, ok)
	assert.Equal(t, testRuntimeOption("python3.12", "python", true, []string{".py"}, "main.py", "handler", []string{"requirements.txt"}), runtime)

	runtime, ok = catalog.runtimeForFile("module.mjs")
	require.True(t, ok)
	assert.Equal(t, "nodejs24.x", runtime.Name)
}

func TestScanSourcesUsesRuntimeCatalogMetadata(t *testing.T) {
	dir := t.TempDir()
	functionsDir := filepath.Join(dir, "volcano", "functions")
	require.NoError(t, os.MkdirAll(filepath.Join(functionsDir, "directory-fn"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(functionsDir, "api-fn"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(functionsDir, "_utils"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "node.js"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "module.mjs"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "python.py"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "ruby.rb"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "custom.jsx"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "_shared.js"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "notes.txt"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "directory-fn", "index.js"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "api-fn", "server.jsx"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "_utils", "index.js"), []byte(""), 0o644))

	catalog := RuntimeCatalogFromOptions([]apiclient.FunctionRuntimeOption{
		testRuntimeOption("nodejs24.x", "nodejs", true, []string{".js", ".mjs"}, "index.js", "handler", []string{"package.json"}),
		testRuntimeOption("python3.12", "python", true, []string{".py"}, "main.py", "handler", []string{"requirements.txt"}),
		testRuntimeOption("ruby3.4", "ruby", true, []string{".rb"}, "main.rb", "handler", []string{"Gemfile", "Gemfile.lock"}),
		testRuntimeOption("custom-jsx", "custom", true, []string{".jsx"}, "server.jsx", "serve", []string{"custom.lock"}),
	})

	sources, err := ScanSources(dir, catalog)
	require.NoError(t, err)

	var names []string
	runtimes := map[string]apiclient.FunctionRuntimeOption{}
	paths := map[string]string{}
	isDir := map[string]bool{}
	for _, source := range sources {
		names = append(names, source.Name)
		runtimes[source.Name] = source.Runtime
		paths[source.Name] = source.Path
		isDir[source.Name] = source.IsDir
	}
	assert.Equal(t, []string{"api-fn", "custom", "directory-fn", "module", "node", "python", "ruby"}, names)
	assert.Equal(t, "nodejs24.x", runtimes["module"].Name)
	assert.Equal(t, "nodejs24.x", runtimes["node"].Name)
	assert.Equal(t, "python3.12", runtimes["python"].Name)
	assert.Equal(t, "ruby3.4", runtimes["ruby"].Name)
	assert.Equal(t, testRuntimeOption("custom-jsx", "custom", true, []string{".jsx"}, "server.jsx", "serve", []string{"custom.lock"}), runtimes["custom"])
	assert.True(t, isDir["directory-fn"])
	assert.True(t, isDir["api-fn"])
	assert.Equal(t, filepath.Join(functionsDir, "api-fn", "server.jsx"), paths["api-fn"])
}

func TestScanSourcesRequiresDirectoryEntrypoints(t *testing.T) {
	dir := t.TempDir()
	functionsDir := filepath.Join(dir, "volcano", "functions")
	require.NoError(t, os.MkdirAll(filepath.Join(functionsDir, "node-dir"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(functionsDir, "python-dir"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(functionsDir, "python-index"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(functionsDir, "ruby-dir"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(functionsDir, "ruby-index"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "node-dir", "index.js"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "python-dir", "main.py"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "python-index", "index.py"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "ruby-dir", "main.rb"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(functionsDir, "ruby-index", "index.rb"), []byte(""), 0o644))

	sources, err := ScanSources(dir, testRuntimeCatalog(t))
	require.NoError(t, err)

	runtimes := map[string]string{}
	for _, source := range sources {
		runtimes[source.Name] = source.Runtime.Name
	}
	assert.Equal(t, map[string]string{
		"node-dir":   "nodejs24.x",
		"python-dir": "python3.12",
		"ruby-dir":   "ruby3.4",
	}, runtimes)
}

// A directory's entry is a runtime entrypoint (index.js, main.py, main.rb),
// else index.mjs, else index.cjs, else a TypeScript index. index.mjs and
// index.cjs are the files Node.js loads the handler's module from without
// index.js, in the order it tries them. They rank after main.py and main.rb,
// which the CLI deployed before it found them, and as a directory with a .ts
// index when another source has the directory's name.
func TestScanSourcesFindsDirectoryEntries(t *testing.T) {
	for _, tc := range []struct {
		name string
		// files are written under volcano/functions.
		files []string
		// want maps each discovered function to its entry, relative to
		// volcano/functions.
		want map[string]string
		// wantRuntime is every discovered function's runtime.
		wantRuntime string
	}{
		{name: "index.js", files: []string{"hello/index.js"}, want: map[string]string{"hello": "hello/index.js"}, wantRuntime: "nodejs24.x"},
		{name: "index.ts", files: []string{"hello/index.ts"}, want: map[string]string{"hello": "hello/index.ts"}, wantRuntime: "nodejs24.x"},
		{name: "index.mjs", files: []string{"hello/index.mjs", "hello/lib.mjs"}, want: map[string]string{"hello": "hello/index.mjs"}, wantRuntime: "nodejs24.x"},
		{name: "index.cjs", files: []string{"hello/index.cjs", "hello/lib.cjs"}, want: map[string]string{"hello": "hello/index.cjs"}, wantRuntime: "nodejs24.x"},
		{name: "index.js wins over index.mjs and index.cjs", files: []string{"hello/index.cjs", "hello/index.js", "hello/index.mjs"}, want: map[string]string{"hello": "hello/index.js"}, wantRuntime: "nodejs24.x"},
		{name: "index.js wins over index.cjs", files: []string{"hello/index.cjs", "hello/index.js"}, want: map[string]string{"hello": "hello/index.js"}, wantRuntime: "nodejs24.x"},
		{name: "index.mjs wins over index.cjs", files: []string{"hello/index.cjs", "hello/index.mjs"}, want: map[string]string{"hello": "hello/index.mjs"}, wantRuntime: "nodejs24.x"},
		{name: "index.mjs wins over typescript", files: []string{"hello/index.mjs", "hello/index.ts", "hello/index.tsx"}, want: map[string]string{"hello": "hello/index.mjs"}, wantRuntime: "nodejs24.x"},
		{name: "index.cjs wins over typescript", files: []string{"hello/index.cjs", "hello/index.mts"}, want: map[string]string{"hello": "hello/index.cjs"}, wantRuntime: "nodejs24.x"},
		{name: "main.py wins over index.mjs", files: []string{"hello/index.mjs", "hello/main.py"}, want: map[string]string{"hello": "hello/main.py"}, wantRuntime: "python3.12"},
		{name: "main.rb wins over index.cjs", files: []string{"hello/index.cjs", "hello/main.rb"}, want: map[string]string{"hello": "hello/main.rb"}, wantRuntime: "ruby3.4"},
		{name: "javascript file wins over index.mjs directory", files: []string{"hello.js", "hello/index.mjs"}, want: map[string]string{"hello": "hello.js"}, wantRuntime: "nodejs24.x"},
		{name: "python file wins over index.cjs directory", files: []string{"hello.py", "hello/index.cjs"}, want: map[string]string{"hello": "hello.py"}, wantRuntime: "python3.12"},
		{name: "index.mjs directory wins over typescript file", files: []string{"hello.ts", "hello/index.mjs"}, want: map[string]string{"hello": "hello/index.mjs"}, wantRuntime: "nodejs24.x"},
		{name: "index.cjs directory wins over jsx file", files: []string{"hello.tsx", "hello/index.cjs"}, want: map[string]string{"hello": "hello/index.cjs"}, wantRuntime: "nodejs24.x"},
		{name: "index.mjs needs to be at the top", files: []string{"hello/src/index.mjs"}, want: map[string]string{}},
		{name: "index.mjs needs to be a file", files: []string{"hello/index.mjs/index.js"}, want: map[string]string{}},
		{name: "another javascript name is no entry", files: []string{"hello/handler.mjs", "hello/index.jsx"}, want: map[string]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			functionsDir := filepath.Join(dir, "volcano", "functions")
			for _, file := range tc.files {
				path := filepath.Join(functionsDir, filepath.FromSlash(file))
				require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
				require.NoError(t, os.WriteFile(path, []byte(""), 0o644))
			}

			sources, err := ScanSources(dir, testRuntimeCatalog(t))
			require.NoError(t, err)

			got := map[string]string{}
			for _, source := range sources {
				rel, err := filepath.Rel(functionsDir, source.Path)
				require.NoError(t, err)
				got[source.Name] = filepath.ToSlash(rel)
				assert.Equal(t, tc.wantRuntime, source.Runtime.Name, source.Name)
			}
			assert.Equal(t, tc.want, got)
			assert.Len(t, sources, len(tc.want), "one source per function")
		})
	}
}

// index.mjs and index.cjs deploy on the default Node.js runtime, so without
// one they are no entry.
func TestScanSourcesNeedsANodeRuntimeForModuleIndexes(t *testing.T) {
	dir := t.TempDir()
	functionsDir := filepath.Join(dir, "volcano", "functions")
	for _, file := range []string{"esm/index.mjs", "cjs/index.cjs"} {
		path := filepath.Join(functionsDir, filepath.FromSlash(file))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(""), 0o644))
	}
	catalog := RuntimeCatalogFromOptions([]apiclient.FunctionRuntimeOption{
		testRuntimeOption("python3.12", "python", true, []string{".py"}, "main.py", "handler", []string{"requirements.txt"}),
		testRuntimeOption("nodejs22.x", "nodejs", false, []string{".js", ".mjs"}, "index.js", "handler", []string{"package.json"}),
	})

	sources, err := ScanSources(dir, catalog)
	require.NoError(t, err)
	assert.Empty(t, sources)
	assert.Equal(t, []string{"cjs", "esm"}, DirectoriesWithoutEntry(dir, catalog))
}

// A directory with no entry at its top is named, so a deploy can say why it
// skipped it. One with an entry is not, even when another source of its name
// deploys instead, and neither are shared code, hidden directories, files, or
// directories packaging never reads: node_modules from a package.json in
// volcano/functions, build output, and paths .gitignore lists.
func TestDirectoriesWithoutEntry(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("volcano/functions/generated/\n"), 0o644))
	functionsDir := filepath.Join(dir, "volcano", "functions")
	for _, file := range []string{
		"package.json",
		"node_modules/pkg/index.js",
		"dist/bundle.js",
		"venv/lib/site.py",
		"generated/types.js",
		"esm/index.mjs",
		"cjs/index.cjs",
		"node/index.js",
		"python/main.py",
		"typed/index.ts",
		"shadowed.js",
		"shadowed/index.ts",
		"nested/src/index.ts",
		"handler/handler.js",
		"empty/.keep",
		"_lib/format.js",
		".cache/data.json",
		"notes.txt",
	} {
		path := filepath.Join(functionsDir, filepath.FromSlash(file))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(""), 0o644))
	}

	assert.Equal(t, []string{"empty", "handler", "nested"}, DirectoriesWithoutEntry(dir, testRuntimeCatalog(t)))
	assert.Empty(t, DirectoriesWithoutEntry(t.TempDir(), testRuntimeCatalog(t)))
}

func TestRuntimeCatalogDirectoryEntryNames(t *testing.T) {
	assert.Equal(t, []string{
		"index.js", "index.mjs", "index.cjs", "index.cts", "index.mts", "index.ts", "index.tsx", "main.py", "main.rb",
	}, testRuntimeCatalog(t).DirectoryEntryNames())

	assert.Equal(t, []string{"main.py"}, RuntimeCatalogFromOptions([]apiclient.FunctionRuntimeOption{
		testRuntimeOption("python3.12", "python", true, []string{".py"}, "main.py", "handler", []string{"requirements.txt"}),
	}).DirectoryEntryNames())
}

func TestScanSourcesMissingDirectoryReturnsEmpty(t *testing.T) {
	sources, err := ScanSources(t.TempDir(), testRuntimeCatalog(t))
	require.NoError(t, err)
	assert.Empty(t, sources)
}

func TestFindSharedLibrariesSkipsFunctionContents(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "volcano", "lib", "_helpers"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "volcano", "functions", "_runtime"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "volcano", "functions", "hello", "nested"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "volcano", "_root.js"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "volcano", "lib", "_helpers", "index.js"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "volcano", "functions", "_runtime", "defaults.js"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "volcano", "functions", "hello", "_private.js"), []byte(""), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "volcano", "functions", "hello", "nested", "_also-private.js"), []byte(""), 0o644))

	shared, err := FindSharedLibraries(dir)
	require.NoError(t, err)

	names := make([]string, 0, len(shared))
	for _, lib := range shared {
		names = append(names, lib.Name)
	}
	assert.ElementsMatch(t, []string{"_root.js", "_runtime", "lib/_helpers"}, names)
}

func testRuntimeCatalog(t *testing.T) RuntimeCatalog {
	t.Helper()
	return RuntimeCatalogFromOptions([]apiclient.FunctionRuntimeOption{
		testRuntimeOption("nodejs24.x", "nodejs", true, []string{".js", ".mjs"}, "index.js", "handler", []string{"package.json", "package-lock.json", "npm-shrinkwrap.json", "pnpm-lock.yaml", "yarn.lock", ".yarnrc.yml"}),
		testRuntimeOption("python3.12", "python", true, []string{".py"}, "main.py", "handler", []string{"requirements.txt"}),
		testRuntimeOption("ruby3.4", "ruby", true, []string{".rb"}, "main.rb", "handler", []string{"Gemfile", "Gemfile.lock"}),
	})
}

func testRuntimeOption(name, language string, isDefault bool, fileExtensions []string, entrypoint, handler string, dependencyManifests []string) apiclient.FunctionRuntimeOption {
	return apiclient.FunctionRuntimeOption{
		Name:     name,
		Language: language,
		Default:  isDefault,
		Deployment: apiclient.FunctionRuntimeDeployment{
			FileExtensions:      fileExtensions,
			Entrypoint:          entrypoint,
			Handler:             handler,
			DependencyManifests: dependencyManifests,
		},
	}
}
