package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/mateimmo14/AI-Lang/internal/checker"
	"github.com/mateimmo14/AI-Lang/internal/compiler"
)

const defaultWatchInterval = 300 * time.Millisecond

type watchOptions struct {
	outPath     string
	outDir      string
	format      compiler.Format
	strict      bool
	verifyPaths bool
	showStats   bool
	vars        map[string]string
	interval    time.Duration
	stdout      io.Writer
	stderr      io.Writer
}

type fileFingerprint struct {
	exists  bool
	modTime int64
	size    int64
	hasHash bool
	hash    [32]byte
}

// Watch compiles file immediately and then polls for changes until Ctrl+C
// (SIGINT/SIGTERM), rebuilding whenever the file is modified.
func Watch(file string, buildArgs ...string) error {
	if strings.TrimSpace(file) == "" {
		return fmt.Errorf("watch requires a non-empty <file.al> path")
	}

	opts, err := parseWatchOptions(buildArgs)
	if err != nil {
		return err
	}

	if _, err := os.Stat(file); err != nil {
		return fmt.Errorf("cannot watch %s: %w", file, err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return watchLoop(ctx, file, opts)
}

func runWatch(args []string) int {
	opts, posArgs, helpShown, err := parseWatchFlags(args, os.Stderr)
	if helpShown {
		return 0
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if len(posArgs) != 1 {
		fmt.Fprintln(os.Stderr, "error: expected exactly one <file.al> argument")
		return 1
	}

	inputPath := posArgs[0]
	if _, err := os.Stat(inputPath); err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot watch %s: %v\n", inputPath, err)
		return 1
	}

	// Reconstruct normalized build flags to delegate cleanly through Watch.
	var flagArgs []string
	if opts.outPath != "" {
		flagArgs = append(flagArgs, "-o", opts.outPath)
	}
	if opts.outDir != "." {
		flagArgs = append(flagArgs, "--out-dir", opts.outDir)
	}
	if opts.format != compiler.FormatMarkdown {
		flagArgs = append(flagArgs, "--format", string(opts.format))
	}
	if opts.strict {
		flagArgs = append(flagArgs, "--strict")
	}
	if opts.verifyPaths {
		flagArgs = append(flagArgs, "--verify-paths")
	}
	if opts.showStats {
		flagArgs = append(flagArgs, "--stats")
	}
	if opts.interval != defaultWatchInterval {
		flagArgs = append(flagArgs, "--interval", opts.interval.String())
	}
	for k, v := range opts.vars {
		flagArgs = append(flagArgs, "--var", k+"="+v)
	}

	if err := Watch(inputPath, flagArgs...); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func parseWatchOptions(args []string) (watchOptions, error) {
	opts, posArgs, helpShown, err := parseWatchFlags(args, io.Discard)
	if helpShown {
		return opts, flag.ErrHelp
	}
	if err != nil {
		return watchOptions{}, err
	}
	if len(posArgs) > 0 {
		return watchOptions{}, fmt.Errorf("unexpected positional argument %q in watch options", posArgs[0])
	}
	return opts, nil
}

func parseWatchFlags(args []string, errOut io.Writer) (watchOptions, []string, bool, error) {
	fs := flag.NewFlagSet("watch", flag.ContinueOnError)
	fs.SetOutput(errOut)

	var outPath, outDir, formatStr, intervalStr string
	var strict, verifyPaths, showStats bool
	vars := make(varMapFlag)

	fs.StringVar(&outPath, "o", "", "output file path or directory")
	fs.StringVar(&outDir, "out-dir", ".", "output directory")
	fs.StringVar(&formatStr, "format", "markdown", "output format (markdown, xml, compact)")
	fs.StringVar(&formatStr, "f", "markdown", "output format (markdown, xml, compact)")
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")
	fs.BoolVar(&verifyPaths, "verify-paths", false, "verify context and target paths exist on disk")
	fs.BoolVar(&showStats, "stats", false, "print token and format stats after building")
	fs.StringVar(&intervalStr, "interval", defaultWatchInterval.String(), "poll interval (e.g. 300ms, 1s)")
	fs.Var(vars, "var", "set or override a param value (key=value)")

	ordered := reorderFlags(args, map[string]bool{
		"o": true, "out-dir": true, "format": true, "f": true, "var": true, "interval": true,
	})
	if err := fs.Parse(ordered); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return watchOptions{}, nil, true, nil
		}
		return watchOptions{}, nil, false, err
	}

	format, err := compiler.ParseFormat(formatStr)
	if err != nil {
		return watchOptions{}, nil, false, err
	}

	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		return watchOptions{}, nil, false, fmt.Errorf("invalid --interval %q: %w", intervalStr, err)
	}
	if interval <= 0 {
		return watchOptions{}, nil, false, fmt.Errorf("invalid --interval %q: duration must be positive", intervalStr)
	}

	return watchOptions{
		outPath:     outPath,
		outDir:      outDir,
		format:      format,
		strict:      strict,
		verifyPaths: verifyPaths,
		showStats:   showStats,
		vars:        map[string]string(vars),
		interval:    interval,
		stdout:      os.Stdout,
		stderr:      os.Stderr,
	}, fs.Args(), false, nil
}

func watchLoop(ctx context.Context, file string, opts watchOptions) error {
	if opts.interval <= 0 {
		opts.interval = defaultWatchInterval
	}
	if opts.outDir == "" {
		opts.outDir = "."
	}
	if opts.format == "" {
		opts.format = compiler.FormatMarkdown
	}
	if opts.stdout == nil {
		opts.stdout = os.Stdout
	}
	if opts.stderr == nil {
		opts.stderr = os.Stderr
	}

	entry := filepath.Clean(file)
	prog, _ := compileWatchTarget(entry, opts)

	fmt.Fprintf(opts.stdout, "Watching %s (press Ctrl+C to stop)...\n", entry)

	watched := mergeWatchedFiles(entry, prog)
	prev := snapshotFiles(watched)

	ticker := time.NewTicker(opts.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Fprintln(opts.stdout, "\nStopped watching.")
			return nil
		case <-ticker.C:
			curr := snapshotFiles(watched)
			changed := diffSnapshots(watched, prev, curr)
			if len(changed) == 0 {
				continue
			}

			fmt.Fprintf(opts.stdout, "[%s] Change detected in %s, rebuilding...\n",
				time.Now().Format("15:04:05"), changed[0])

			rebuiltProg, _ := compileWatchTarget(entry, opts)
			if rebuiltProg != nil && len(rebuiltProg.Dependencies) > 0 {
				watched = mergeWatchedFiles(entry, rebuiltProg)
			}
			prev = snapshotFiles(watched)
		}
	}
}

func mergeWatchedFiles(entry string, prog *checker.ResolvedProgram) []string {
	seen := map[string]bool{entry: true}
	files := []string{entry}
	if prog == nil {
		return files
	}
	for _, dep := range prog.Dependencies {
		clean := filepath.Clean(dep)
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true
		files = append(files, clean)
	}
	return files
}

func compileWatchTarget(file string, opts watchOptions) (*checker.ResolvedProgram, bool) {
	prog, diags := checker.CheckFileWithOptions(file, checker.CheckOptions{
		Vars:        opts.vars,
		VerifyPaths: opts.verifyPaths,
	})
	hasErr, hasWarn := writeDiagnostics(opts.stderr, diags)
	if hasErr || (opts.strict && hasWarn) {
		return prog, false
	}

	out, steps := compiler.CompileWithFormat(prog, opts.format)
	dest := resolveOutputPath(opts.outPath, opts.outDir, prog, opts.format)
	if dir := filepath.Dir(dest); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(opts.stderr, "error: cannot create output directory %s: %v\n", dir, err)
			return prog, false
		}
	}
	if err := os.WriteFile(dest, []byte(out), 0o644); err != nil {
		fmt.Fprintf(opts.stderr, "error: cannot write %s: %v\n", dest, err)
		return prog, false
	}

	fmt.Fprintf(opts.stdout, "Compiled %s -> %s (%d steps)\n", file, dest, steps)
	if opts.showStats {
		printStatsTable(opts.stdout, compiler.CollectStats(prog))
	}
	return prog, true
}

func writeDiagnostics(w io.Writer, diags []checker.Diagnostic) (hasErr bool, hasWarn bool) {
	for _, d := range diags {
		if d.Severity == "error" {
			hasErr = true
		} else if d.Severity == "warning" {
			hasWarn = true
		}
		fmt.Fprintln(w, d.String())
	}
	return hasErr, hasWarn
}

func snapshotFiles(paths []string) map[string]fileFingerprint {
	snap := make(map[string]fileFingerprint, len(paths))
	for _, p := range paths {
		snap[p] = fingerprintFile(p)
	}
	return snap
}

func fingerprintFile(path string) fileFingerprint {
	info, err := os.Stat(path)
	if err != nil {
		return fileFingerprint{exists: false}
	}
	fp := fileFingerprint{
		exists:  true,
		modTime: info.ModTime().UnixNano(),
		size:    info.Size(),
	}
	if !info.IsDir() && info.Size() <= 1<<20 {
		if b, err := os.ReadFile(path); err == nil {
			fp.hasHash = true
			fp.hash = sha256.Sum256(b)
		}
	}
	return fp
}

func diffSnapshots(paths []string, prev, curr map[string]fileFingerprint) []string {
	var changed []string
	for _, p := range paths {
		if prev[p] != curr[p] {
			changed = append(changed, p)
		}
	}
	return changed
}
