package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type clipboardTool struct {
	name string
	args []string
}

var clipboardCandidates = []clipboardTool{
	{name: "wl-copy"},
	{name: "xclip", args: []string{"-selection", "clipboard"}},
	{name: "xsel", args: []string{"--clipboard", "--input"}},
	{name: "pbcopy"},
}

// Package-level hooks overridden in unit tests.
var (
	clipboardLookPath = exec.LookPath
	clipboardRunner   = defaultClipboardRunner
)

func detectClipboard(lookPath func(string) (string, error)) (clipboardTool, error) {
	for _, cand := range clipboardCandidates {
		if _, err := lookPath(cand.name); err == nil {
			return cand, nil
		}
	}
	return clipboardTool{}, fmt.Errorf("no clipboard tool found (tried wl-copy, xclip, xsel, pbcopy)")
}

func defaultClipboardRunner(tool clipboardTool, text string) error {
	cmd := exec.Command(tool.name, tool.args...)
	cmd.Stdin = strings.NewReader(text)
	// Leave Stdout nil so backgrounding clipboard tools (especially wl-copy) do not hang.
	if tool.name == "wl-copy" {
		return cmd.Run()
	}
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errBuf.String())
		if msg != "" {
			return fmt.Errorf("%s: %s", tool.name, msg)
		}
		return fmt.Errorf("%s: %w", tool.name, err)
	}
	return nil
}

func copyToClipboard(text string) error {
	tool, err := detectClipboard(clipboardLookPath)
	if err != nil {
		return err
	}
	return clipboardRunner(tool, text)
}
