package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mateimmo14/AI-Lang/internal/checker"
	"github.com/mateimmo14/AI-Lang/internal/compiler"
)

func captureStdout(t *testing.T, fn func() int) (int, string) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	code := fn()
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	r.Close()
	return code, buf.String()
}

func TestResolveOutputPath(t *testing.T) {
	existingDir := t.TempDir()
	namedProg := &checker.ResolvedProgram{OutputName: "UPDATE_DOCS"}
	defaultProg := &checker.ResolvedProgram{OutputName: "PROMPT"}

	if got := resolveOutputPath(existingDir, ".", namedProg, compiler.FormatMarkdown); got != filepath.Join(existingDir, "UPDATE_DOCS.md") {
		t.Fatalf("existing dir named: got %q", got)
	}
	if got := resolveOutputPath(existingDir, ".", defaultProg, compiler.FormatMarkdown); got != filepath.Join(existingDir, "PROMPT.md") {
		t.Fatalf("existing dir default: got %q", got)
	}

	trailingDir := filepath.Join(existingDir, "nested") + string(os.PathSeparator)
	if got := resolveOutputPath(trailingDir, ".", namedProg, compiler.FormatXML); got != filepath.Join(existingDir, "nested", "UPDATE_DOCS.xml") {
		t.Fatalf("trailing slash xml: got %q", got)
	}

	exactFile := filepath.Join(existingDir, "custom.md")
	if got := resolveOutputPath(exactFile, ".", namedProg, compiler.FormatMarkdown); got != exactFile {
		t.Fatalf("exact file path: got %q, want %q", got, exactFile)
	}
}

func TestRunBuildOutputDirectoryAndFile(t *testing.T) {
	tmp := t.TempDir()

	namedAL := filepath.Join(tmp, "docs.al")
	if err := os.WriteFile(namedAL, []byte("name \"UPDATE_DOCS\"\ntype file \"API.md\"\nprompt(\"Update API.md\").proceed()\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	defaultAL := filepath.Join(tmp, "main.al")
	if err := os.WriteFile(defaultAL, []byte("type file \"main.go\"\nprompt(\"Build main.go\").proceed()\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Existing directory with named .al -> <existingDir>/UPDATE_DOCS.md
	outDir1 := filepath.Join(tmp, "out1")
	if err := os.MkdirAll(outDir1, 0o755); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{namedAL, "-o", outDir1}); code != 0 {
		t.Fatalf("expected exit 0 for existing dir, got %d", code)
	}
	if _, err := os.Stat(filepath.Join(outDir1, "UPDATE_DOCS.md")); err != nil {
		t.Fatalf("expected UPDATE_DOCS.md inside %s: %v", outDir1, err)
	}

	// 2. Existing directory with default .al -> <existingDir>/PROMPT.md
	outDir2 := filepath.Join(tmp, "out2")
	if err := os.MkdirAll(outDir2, 0o755); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{defaultAL, "-o", outDir2}); code != 0 {
		t.Fatalf("expected exit 0 for existing dir default, got %d", code)
	}
	if _, err := os.Stat(filepath.Join(outDir2, "PROMPT.md")); err != nil {
		t.Fatalf("expected PROMPT.md inside %s: %v", outDir2, err)
	}

	// 3. Non-existent directory with trailing slash + --format xml -> creates dir & writes UPDATE_DOCS.xml
	outDir3 := filepath.Join(tmp, "dist") + "/"
	if code := run([]string{namedAL, "-o", outDir3, "--format", "xml"}); code != 0 {
		t.Fatalf("expected exit 0 for trailing slash dir, got %d", code)
	}
	if _, err := os.Stat(filepath.Join(tmp, "dist", "UPDATE_DOCS.xml")); err != nil {
		t.Fatalf("expected dist/UPDATE_DOCS.xml: %v", err)
	}

	// 4. Exact file path -> writes custom.md
	customPath := filepath.Join(tmp, "custom.md")
	if code := run([]string{namedAL, "-o", customPath}); code != 0 {
		t.Fatalf("expected exit 0 for exact file, got %d", code)
	}
	if _, err := os.Stat(customPath); err != nil {
		t.Fatalf("expected %s: %v", customPath, err)
	}
}

func TestDetectClipboardPriorityAndErrors(t *testing.T) {
	// wl-copy takes priority over xclip/xsel/pbcopy
	tool, err := detectClipboard(func(name string) (string, error) {
		if name == "wl-copy" || name == "xclip" {
			return "/usr/bin/" + name, nil
		}
		return "", fmt.Errorf("not found")
	})
	if err != nil || tool.name != "wl-copy" {
		t.Fatalf("expected wl-copy, got %+v, err=%v", tool, err)
	}

	// xclip selected when wl-copy missing
	tool2, err := detectClipboard(func(name string) (string, error) {
		if name == "xclip" || name == "pbcopy" {
			return "/usr/bin/" + name, nil
		}
		return "", fmt.Errorf("not found")
	})
	if err != nil || tool2.name != "xclip" || len(tool2.args) != 2 {
		t.Fatalf("expected xclip with args, got %+v, err=%v", tool2, err)
	}

	// None installed -> clear error
	_, errNone := detectClipboard(func(name string) (string, error) {
		return "", fmt.Errorf("missing")
	})
	if errNone == nil || !strings.Contains(errNone.Error(), "no clipboard tool found") {
		t.Fatalf("expected missing clipboard tool error, got %v", errNone)
	}
}

func TestRunCopyWithMockClipboardAndVar(t *testing.T) {
	tmp := t.TempDir()
	spec := filepath.Join(tmp, "svc.al")
	src := `type new file "cmd/${service}/main.go"
param service
param dsn = "sqlite://local.db"

function main:
    prompt("Start ${service} with ${dsn}").proceed()
`
	if err := os.WriteFile(spec, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	oldLook := clipboardLookPath
	oldRun := clipboardRunner
	t.Cleanup(func() {
		clipboardLookPath = oldLook
		clipboardRunner = oldRun
	})

	var copiedText string
	var usedTool string
	clipboardLookPath = func(name string) (string, error) {
		if name == "wl-copy" {
			return "/usr/bin/wl-copy", nil
		}
		return "", fmt.Errorf("missing")
	}
	clipboardRunner = func(tool clipboardTool, text string) error {
		usedTool = tool.name
		copiedText = text
		return nil
	}

	code, out := captureStdout(t, func() int {
		return run([]string{"copy", spec, "--var", "service=billing", "--var", "dsn=host=db=1", "-f", "compact"})
	})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if usedTool != "wl-copy" {
		t.Fatalf("expected wl-copy, got %q", usedTool)
	}
	if !strings.Contains(copiedText, "Start billing with host=db=1") {
		t.Fatalf("copied text missing interpolated var:\n%s", copiedText)
	}
	if !strings.Contains(out, "Copied ") || !strings.Contains(out, "steps, ~") || !strings.Contains(out, "tokens)") {
		t.Fatalf("unexpected copy confirmation: %q", out)
	}
}

func TestRunParamsCheckVerifyPathsStatsAndDiff(t *testing.T) {
	tmp := t.TempDir()

	// Create context & target files for --verify-paths
	ctxFile := filepath.Join(tmp, "API.md")
	if err := os.WriteFile(ctxFile, []byte("# API\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	editTarget := filepath.Join(tmp, "main.go")
	if err := os.WriteFile(editTarget, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	schemaFile := filepath.Join(tmp, "schema.sql")
	if err := os.WriteFile(schemaFile, []byte("CREATE TABLE t (id INT);\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	spec := filepath.Join(tmp, "app.al")
	src := `name "APP_SPEC"
type edit file "main.go"
param env = "dev"
context "API.md"
embed "schema.sql"

function main:
    prompt("Configure ${env} server").proceed()
    verify "Server passes healthcheck"
`
	if err := os.WriteFile(spec, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	// Change cwd temporarily so relative "API.md" and "main.go" resolve cleanly.
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWd) })

	// 1. check --verify-paths succeeds
	if code := run([]string{"check", spec, "--verify-paths", "--var", "env=prod"}); code != 0 {
		t.Fatalf("expected check --verify-paths to pass, got %d", code)
	}

	// 2. check --verify-paths fails when context missing
	badCtx := filepath.Join(tmp, "badctx.al")
	if err := os.WriteFile(badCtx, []byte("type run\ncontext \"NOPE.md\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"check", badCtx, "--verify-paths"}); code == 0 {
		t.Fatalf("expected check --verify-paths to fail on missing context")
	}

	// 3. stats prints comparison table
	statsCode, statsOut := captureStdout(t, func() int {
		return run([]string{"stats", spec, "--var", "env=prod"})
	})
	if statsCode != 0 {
		t.Fatalf("expected stats exit 0, got %d", statsCode)
	}
	for _, want := range []string{"steps=2", "embedded=1 files", "markdown", "xml", "compact", "~"} {
		if !strings.Contains(statsOut, want) {
			t.Fatalf("stats output missing %q:\n%s", want, statsOut)
		}
	}

	// 4. diff: missing -> exit 1
	outDir := filepath.Join(tmp, "out")
	diffMissingCode, diffMissingOut := captureStdout(t, func() int {
		return run([]string{"diff", spec, "-o", outDir, "--var", "env=staging"})
	})
	if diffMissingCode != 1 || !strings.Contains(diffMissingOut, "Missing:") {
		t.Fatalf("expected diff missing exit 1, got %d (%q)", diffMissingCode, diffMissingOut)
	}

	// 5. build with --stats, then diff -> Up to date (exit 0)
	buildCode, buildOut := captureStdout(t, func() int {
		return run([]string{spec, "-o", outDir, "--var", "env=staging", "--stats"})
	})
	if buildCode != 0 || !strings.Contains(buildOut, "EST. TOKENS") {
		t.Fatalf("expected build --stats exit 0, got %d (%q)", buildCode, buildOut)
	}

	diffCleanCode, diffCleanOut := captureStdout(t, func() int {
		return run([]string{"diff", spec, "-o", outDir, "--var", "env=staging"})
	})
	if diffCleanCode != 0 || !strings.Contains(diffCleanOut, "Up to date:") {
		t.Fatalf("expected diff up to date exit 0, got %d (%q)", diffCleanCode, diffCleanOut)
	}

	// 6. diff with different --var -> prints diff and exits 1
	diffDirtyCode, diffDirtyOut := captureStdout(t, func() int {
		return run([]string{"diff", spec, "-o", outDir, "--var", "env=production"})
	})
	if diffDirtyCode != 1 || !strings.Contains(diffDirtyOut, "-Configure staging server") || !strings.Contains(diffDirtyOut, "+Configure production server") {
		t.Fatalf("expected diff hunk with exit 1, got %d:\n%s", diffDirtyCode, diffDirtyOut)
	}
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func waitForFileContains(t *testing.T, path, substr string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(b), substr) {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	b, _ := os.ReadFile(path)
	t.Fatalf("timed out waiting for %s to contain %q; current contents:\n%s", path, substr, string(b))
}

func TestWatchMissingFileAndLoopRebuilds(t *testing.T) {
	// 1. Missing file returns a clear error immediately.
	if err := Watch(filepath.Join(t.TempDir(), "does_not_exist.al")); err == nil {
		t.Fatalf("expected Watch on missing file to return error")
	}

	tmp := t.TempDir()
	spec := filepath.Join(tmp, "main.al")
	dep := filepath.Join(tmp, "handler.go")
	outFile := filepath.Join(tmp, "PROMPT.md")

	if err := os.WriteFile(dep, []byte("line1\nline2\nline3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	initialSpec := `type file "handler.go"
embed "handler.go" lines 1-2
function main:
    prompt("Initial task").proceed()
`
	if err := os.WriteFile(spec, []byte(initialSpec), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr syncBuffer
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- watchLoop(ctx, spec, watchOptions{
			outPath:  outFile,
			format:   compiler.FormatMarkdown,
			interval: 20 * time.Millisecond,
			stdout:   &stdout,
			stderr:   &stderr,
		})
	}()

	// Initial build happens right away.
	waitForFileContains(t, outFile, "Initial task")
	waitForFileContains(t, outFile, "line1\nline2")

	// 2. Modify the .al file -> triggers rebuild.
	updatedSpec := `type file "handler.go"
embed "handler.go" lines 2-3
function main:
    prompt("Updated task").proceed()
`
	if err := os.WriteFile(spec, []byte(updatedSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForFileContains(t, outFile, "Updated task")
	waitForFileContains(t, outFile, "line2\nline3")

	// 3. Modify the embedded dependency -> triggers rebuild automatically.
	if err := os.WriteFile(dep, []byte("line1\nline2_edited\nline3_edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForFileContains(t, outFile, "line2_edited\nline3_edited")

	// 4. Introduce an error, then fix it -> loop stays alive and recovers.
	if err := os.WriteFile(spec, []byte("prompt(\"missing type\")\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(stderr.String(), "missing required 'type' directive") {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !strings.Contains(stderr.String(), "missing required 'type' directive") {
		t.Fatalf("expected error diagnostic in stderr, got:\n%s", stderr.String())
	}

	recoveredSpec := `type file "handler.go"
function main:
    prompt("Recovered task").proceed()
`
	if err := os.WriteFile(spec, []byte(recoveredSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForFileContains(t, outFile, "Recovered task")

	// 5. Cancel context (simulating Ctrl+C) -> clean exit.
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("expected nil error on stop, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("watchLoop did not exit after cancel")
	}

	if !strings.Contains(stdout.String(), "Stopped watching.") {
		t.Fatalf("expected stop message in stdout, got:\n%s", stdout.String())
	}
}
