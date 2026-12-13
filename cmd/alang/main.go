package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mateimmo14/AI-Lang/internal/checker"
	"github.com/mateimmo14/AI-Lang/internal/compiler"
)

const version = "v0.3.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage()
		return 1
	}

	switch args[0] {
	case "help", "-h", "--help":
		printUsage()
		return 0
	case "version", "-v", "--version":
		fmt.Printf("alang %s\n", version)
		return 0
	case "build":
		return runBuild(args[1:])
	case "check":
		return runCheck(args[1:])
	case "copy":
		return runCopy(args[1:])
	case "stats":
		return runStats(args[1:])
	case "diff":
		return runDiff(args[1:])
	case "watch":
		return runWatch(args[1:])
	case "init":
		return runInit(args[1:])
	default:
		// Primary shorthand: `alang file.al [flags]` (or `alang [flags] file.al`)
		return runBuild(args)
	}
}

func printUsage() {
	fmt.Print(`AI-Lang (alang) — compile .al files into structured PROMPT.md execution sheets

Usage:
  alang <file.al> [flags]          Compile <file.al> into PROMPT.md (or <name>.md)
  alang build <file.al> [flags]    Same as 'alang <file.al>'
  alang copy <file.al> [flags]     Compile <file.al> and copy output to system clipboard
  alang check <file.al> [flags]    Validate syntax, imports, params, and rules
  alang stats <file.al> [flags]    Show step count, embedded bytes, and token estimates
  alang diff <file.al> [flags]     Compare compiled output against existing file on disk
  alang watch <file.al> [flags]    Watch <file.al> (and dependencies) and rebuild on change
  alang init [file.al] [flags]     Create a starter .al file
  alang version                    Print alang version
  alang help                       Show this help

Common flags (build, copy, check, stats, diff, watch):
  --var key=value     Set or override a 'param' value (repeatable)
  --verify-paths      Verify context and target paths exist on disk
  --strict            Treat warnings as errors

Build / Copy / Diff / Watch flags:
  -f, --format <fmt>  Output format: markdown (default), xml, or compact
  -o <path>           Output file path, or directory (build/diff/watch)
  --out-dir <dir>     Write output inside <dir> (default: current directory)
  --stdout            Print compiled output to stdout instead of writing a file (build)
  --stats             Print token & format statistics after building (build/watch)
  --interval <dur>    Poll interval for watch mode (default: 300ms)

Init flags:
  --type <file|run>   Target mode (default: file)
  --target <path>     Target file path when --type=file (default: main.go)
  --name <NAME>       Optional output Markdown name (e.g. UPDATE_DOCS)
  --force             Overwrite existing .al file
`)
}

type varMapFlag map[string]string

func (v varMapFlag) String() string {
	return fmt.Sprintf("%v", map[string]string(v))
}

func (v varMapFlag) Set(raw string) error {
	idx := strings.IndexByte(raw, '=')
	if idx <= 0 {
		return fmt.Errorf("invalid --var %q (expected key=value)", raw)
	}
	key := strings.TrimSpace(raw[:idx])
	if key == "" {
		return fmt.Errorf("invalid --var %q (empty key)", raw)
	}
	v[key] = raw[idx+1:]
	return nil
}

// reorderFlags moves flag tokens before positional arguments so Go's flag.FlagSet
// accepts flags both before and after `<file.al>` (e.g. `alang file.al --stdout`).
func reorderFlags(args []string, valueFlags map[string]bool) []string {
	var flagsPart, posPart []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			posPart = append(posPart, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flagsPart = append(flagsPart, a)
			name := strings.TrimLeft(a, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && i+1 < len(args) {
				i++
				flagsPart = append(flagsPart, args[i])
			}
			continue
		}
		posPart = append(posPart, a)
	}
	return append(flagsPart, posPart...)
}

func runBuild(args []string) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var outPath, outDir, formatStr string
	var toStdout, strict, verifyPaths, showStats bool
	vars := make(varMapFlag)
	fs.StringVar(&outPath, "o", "", "output file path or directory")
	fs.StringVar(&outDir, "out-dir", ".", "output directory")
	fs.StringVar(&formatStr, "format", "markdown", "output format (markdown, xml, compact)")
	fs.StringVar(&formatStr, "f", "markdown", "output format (markdown, xml, compact)")
	fs.BoolVar(&toStdout, "stdout", false, "write output to stdout")
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")
	fs.BoolVar(&verifyPaths, "verify-paths", false, "verify context and target paths exist on disk")
	fs.BoolVar(&showStats, "stats", false, "print token and format stats after compiling")
	fs.Var(vars, "var", "set or override a param value (key=value)")

	ordered := reorderFlags(args, map[string]bool{
		"o": true, "out-dir": true, "format": true, "f": true, "var": true,
	})
	if err := fs.Parse(ordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	format, err := compiler.ParseFormat(formatStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "error: expected exactly one <file.al> argument")
		return 1
	}
	inputPath := fs.Arg(0)

	prog, diags := checker.CheckFileWithOptions(inputPath, checker.CheckOptions{
		Vars:        map[string]string(vars),
		VerifyPaths: verifyPaths,
	})
	hasErr, hasWarn := printDiagnostics(diags)
	if hasErr || (strict && hasWarn) {
		return 1
	}

	out, steps := compiler.CompileWithFormat(prog, format)
	if toStdout {
		fmt.Print(out)
		if showStats {
			printStatsTable(os.Stderr, compiler.CollectStats(prog))
		}
		return 0
	}

	dest := resolveOutputPath(outPath, outDir, prog, format)
	if dir := filepath.Dir(dest); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "error: cannot create output directory %s: %v\n", dir, err)
			return 1
		}
	}
	if err := os.WriteFile(dest, []byte(out), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot write %s: %v\n", dest, err)
		return 1
	}
	fmt.Printf("Compiled %s -> %s (%d steps)\n", inputPath, dest, steps)
	if showStats {
		printStatsTable(os.Stdout, compiler.CollectStats(prog))
	}
	return 0
}

// resolveOutputPath chooses the destination file path. If outPath is omitted, it
// places the default filename inside outDir. If outPath ends with a path separator
// or refers to an existing directory, the default filename (.al `name` or PROMPT)
// is placed inside outPath.
func resolveOutputPath(outPath, outDir string, prog *checker.ResolvedProgram, format compiler.Format) string {
	defaultName := compiler.OutputFilenameForFormat(prog, format)
	if outPath == "" {
		return filepath.Join(outDir, defaultName)
	}
	if strings.HasSuffix(outPath, "/") || strings.HasSuffix(outPath, string(os.PathSeparator)) {
		return filepath.Join(outPath, defaultName)
	}
	if info, err := os.Stat(outPath); err == nil && info.IsDir() {
		return filepath.Join(outPath, defaultName)
	}
	return outPath
}

func runCheck(args []string) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var strict, verifyPaths bool
	vars := make(varMapFlag)
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")
	fs.BoolVar(&verifyPaths, "verify-paths", false, "verify context and target paths exist on disk")
	fs.Var(vars, "var", "set or override a param value (key=value)")

	ordered := reorderFlags(args, map[string]bool{"var": true})
	if err := fs.Parse(ordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "error: expected exactly one <file.al> argument")
		return 1
	}
	inputPath := fs.Arg(0)

	prog, diags := checker.CheckFileWithOptions(inputPath, checker.CheckOptions{
		Vars:        map[string]string(vars),
		VerifyPaths: verifyPaths,
	})
	hasErr, hasWarn := printDiagnostics(diags)
	if hasErr || (strict && hasWarn) {
		return 1
	}

	_, steps := compiler.Compile(prog)
	fmt.Printf("OK: %s -> %s (%d steps)\n", inputPath, compiler.OutputFilename(prog), steps)
	return 0
}

func runCopy(args []string) int {
	fs := flag.NewFlagSet("copy", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var formatStr string
	var strict, verifyPaths bool
	vars := make(varMapFlag)
	fs.StringVar(&formatStr, "format", "markdown", "output format (markdown, xml, compact)")
	fs.StringVar(&formatStr, "f", "markdown", "output format (markdown, xml, compact)")
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")
	fs.BoolVar(&verifyPaths, "verify-paths", false, "verify context and target paths exist on disk")
	fs.Var(vars, "var", "set or override a param value (key=value)")

	ordered := reorderFlags(args, map[string]bool{"format": true, "f": true, "var": true})
	if err := fs.Parse(ordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	format, err := compiler.ParseFormat(formatStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "error: expected exactly one <file.al> argument")
		return 1
	}
	inputPath := fs.Arg(0)

	prog, diags := checker.CheckFileWithOptions(inputPath, checker.CheckOptions{
		Vars:        map[string]string(vars),
		VerifyPaths: verifyPaths,
	})
	hasErr, hasWarn := printDiagnostics(diags)
	if hasErr || (strict && hasWarn) {
		return 1
	}

	out, steps := compiler.CompileWithFormat(prog, format)
	if err := copyToClipboard(out); err != nil {
		fmt.Fprintf(os.Stderr, "error: clipboard copy failed: %v\n", err)
		return 1
	}
	tokens := compiler.EstimateTokens(out)
	fmt.Printf("Copied %s to clipboard (%d steps, ~%d tokens)\n", inputPath, steps, tokens)
	return 0
}

func runStats(args []string) int {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var strict, verifyPaths bool
	vars := make(varMapFlag)
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")
	fs.BoolVar(&verifyPaths, "verify-paths", false, "verify context and target paths exist on disk")
	fs.Var(vars, "var", "set or override a param value (key=value)")

	ordered := reorderFlags(args, map[string]bool{"var": true})
	if err := fs.Parse(ordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "error: expected exactly one <file.al> argument")
		return 1
	}
	inputPath := fs.Arg(0)

	prog, diags := checker.CheckFileWithOptions(inputPath, checker.CheckOptions{
		Vars:        map[string]string(vars),
		VerifyPaths: verifyPaths,
	})
	hasErr, hasWarn := printDiagnostics(diags)
	if hasErr || (strict && hasWarn) {
		return 1
	}

	printStatsTable(os.Stdout, compiler.CollectStats(prog))
	return 0
}

func printStatsTable(w io.Writer, st compiler.ProgramStats) {
	fmt.Fprintf(w, "Stats for %s (mode=%s, steps=%d, embedded=%d files / %d bytes)\n",
		st.SourceFile, st.Mode, st.Steps, st.EmbeddedFiles, st.EmbeddedBytes)
	fmt.Fprintf(w, "  %-10s %8s %7s %11s\n", "FORMAT", "BYTES", "LINES", "EST. TOKENS")
	for _, f := range st.Formats {
		fmt.Fprintf(w, "  %-10s %8d %7d %11s\n", f.Format, f.Bytes, f.Lines, fmt.Sprintf("~%d", f.Tokens))
	}
}

func runDiff(args []string) int {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var outPath, outDir, formatStr string
	var strict, verifyPaths bool
	vars := make(varMapFlag)
	fs.StringVar(&outPath, "o", "", "output file path or directory")
	fs.StringVar(&outDir, "out-dir", ".", "output directory")
	fs.StringVar(&formatStr, "format", "markdown", "output format (markdown, xml, compact)")
	fs.StringVar(&formatStr, "f", "markdown", "output format (markdown, xml, compact)")
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")
	fs.BoolVar(&verifyPaths, "verify-paths", false, "verify context and target paths exist on disk")
	fs.Var(vars, "var", "set or override a param value (key=value)")

	ordered := reorderFlags(args, map[string]bool{
		"o": true, "out-dir": true, "format": true, "f": true, "var": true,
	})
	if err := fs.Parse(ordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	format, err := compiler.ParseFormat(formatStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "error: expected exactly one <file.al> argument")
		return 1
	}
	inputPath := fs.Arg(0)

	prog, diags := checker.CheckFileWithOptions(inputPath, checker.CheckOptions{
		Vars:        map[string]string(vars),
		VerifyPaths: verifyPaths,
	})
	hasErr, hasWarn := printDiagnostics(diags)
	if hasErr || (strict && hasWarn) {
		return 1
	}

	out, _ := compiler.CompileWithFormat(prog, format)
	dest := resolveOutputPath(outPath, outDir, prog, format)

	existingBytes, err := os.ReadFile(dest)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Missing: %s (run 'alang %s' to generate)\n", dest, inputPath)
			return 1
		}
		fmt.Fprintf(os.Stderr, "error: cannot read %s: %v\n", dest, err)
		return 1
	}

	existing := string(existingBytes)
	if existing == out {
		fmt.Printf("Up to date: %s\n", dest)
		return 0
	}

	fmt.Print(unifiedDiff(dest, dest+" (compiled)", existing, out))
	return 1
}

func runInit(args []string) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var mode, target, name string
	var force bool
	fs.StringVar(&mode, "type", "file", "mode: file or run")
	fs.StringVar(&target, "target", "main.go", "target file when --type=file")
	fs.StringVar(&name, "name", "", "output Markdown name")
	fs.BoolVar(&force, "force", false, "overwrite existing file")

	ordered := reorderFlags(args, map[string]bool{"type": true, "target": true, "name": true})
	if err := fs.Parse(ordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}

	outFile := "prompt.al"
	if fs.NArg() >= 1 {
		outFile = fs.Arg(0)
	}
	if mode != "file" && mode != "run" {
		fmt.Fprintf(os.Stderr, "error: invalid --type %q (must be 'file' or 'run')\n", mode)
		return 1
	}

	if !force {
		if _, err := os.Stat(outFile); err == nil {
			fmt.Fprintf(os.Stderr, "error: %s already exists (use --force to overwrite)\n", outFile)
			return 1
		}
	}

	var sb strings.Builder
	if name != "" {
		sb.WriteString(fmt.Sprintf("name %q\n", name))
	}
	if mode == "file" {
		sb.WriteString(fmt.Sprintf("type file %q\n\n", target))
		sb.WriteString("rule \"Keep code clean, idiomatic, and well-tested\"\n\n")
		sb.WriteString("function main:\n")
		sb.WriteString("    prompt(\"Implement the main entrypoint\").proceed()\n")
		sb.WriteString("    verify \"Code compiles and passes unit tests\"\n")
	} else {
		sb.WriteString("type run\n\n")
		sb.WriteString("rule \"Keep changes focused and verifiable\"\n\n")
		sb.WriteString("step \"Build\":\n")
		sb.WriteString("    prompt(\"Describe the multi-file task to carry out\").proceed()\n")
		sb.WriteString("    verify \"All checks pass\"\n")
	}

	if err := os.WriteFile(outFile, []byte(sb.String()), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot write %s: %v\n", outFile, err)
		return 1
	}
	fmt.Printf("Created %s\n", outFile)
	return 0
}

func printDiagnostics(diags []checker.Diagnostic) (hasErr bool, hasWarn bool) {
	for _, d := range diags {
		if d.Severity == "error" {
			hasErr = true
		} else if d.Severity == "warning" {
			hasWarn = true
		}
		fmt.Fprintln(os.Stderr, d.String())
	}
	return hasErr, hasWarn
}
