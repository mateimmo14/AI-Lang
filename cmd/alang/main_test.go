package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mateimmo14/AI-Lang/internal/checker"
	"github.com/mateimmo14/AI-Lang/internal/compiler"
)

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
