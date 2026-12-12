package checker

import (
	"fmt"
	"strings"
	"testing"
)

func memLoader(files map[string]string) FileLoader {
	return func(path string) (string, error) {
		src, ok := files[path]
		if !ok {
			return "", fmt.Errorf("file not found: %s", path)
		}
		return src, nil
	}
}

func TestCheckerExample1DeferredProceed(t *testing.T) {
	src := `type file "main.go"
mux = prompt("Set up a http.ServeMux to handle services, name it mux")
function main:
    mux.proceed()
    setup_api = prompt("Read API.md and set up using the mux ServeMux")
    setup_api.proceed("inspect all of them")
`
	prog, diags := CheckSource("ex1.al", src, nil)
	if HasErrors(diags) {
		t.Fatalf("unexpected errors: %v", diags)
	}
	if len(diags) != 0 {
		t.Fatalf("expected zero warnings, got %v", diags)
	}
	if prog.Mode != "file" || prog.TargetFile != "main.go" {
		t.Fatalf("unexpected mode/target: %s / %s", prog.Mode, prog.TargetFile)
	}
	// Top-level should contain ONLY SectionItem("function", "main"), NOT mux.
	if len(prog.Items) != 1 {
		t.Fatalf("expected 1 top-level item (function main), got %d: %#v", len(prog.Items), prog.Items)
	}
	sec, ok := prog.Items[0].(*SectionItem)
	if !ok || sec.Kind != "function" || sec.Name != "main" {
		t.Fatalf("expected function main section, got %#v", prog.Items[0])
	}
	if len(sec.Items) != 2 {
		t.Fatalf("expected 2 steps inside main, got %d", len(sec.Items))
	}
	p1 := sec.Items[0].(*PromptStep)
	if !strings.Contains(p1.Instruction, "ServeMux") {
		t.Fatalf("unexpected step 1 instruction: %q", p1.Instruction)
	}
	p2 := sec.Items[1].(*PromptStep)
	if p2.Further != "inspect all of them" {
		t.Fatalf("unexpected step 2 further: %q", p2.Further)
	}
}

func TestCheckerExample2UnproceededPromptWarning(t *testing.T) {
	src := `type run
setup_project = prompt("Make a Git project...")
`
	prog, diags := CheckSource("ex2.al", src, nil)
	if HasErrors(diags) {
		t.Fatalf("unexpected errors: %v", diags)
	}
	if len(diags) != 1 || diags[0].Severity != "warning" {
		t.Fatalf("expected 1 warning for un-proceeded prompt, got %v", diags)
	}
	if len(prog.Items) != 1 {
		t.Fatalf("expected 1 emitted step in-place, got %d", len(prog.Items))
	}
	ps, ok := prog.Items[0].(*PromptStep)
	if !ok || ps.Instruction != "Make a Git project..." {
		t.Fatalf("unexpected emitted item: %#v", prog.Items[0])
	}
}

func TestCheckerFunctionForbiddenInTypeRun(t *testing.T) {
	src := `type run
function main:
    prompt("not allowed").proceed()
`
	_, diags := CheckSource("bad.al", src, nil)
	if !HasErrors(diags) {
		t.Fatalf("expected error for function in type run")
	}
	if !strings.Contains(diags[0].Message, "functions are not allowed when type is \"run\"") {
		t.Fatalf("unexpected error message: %s", diags[0].Message)
	}
}

func TestCheckerImportsAndUnusedImportedPromptNoWarn(t *testing.T) {
	loader := memLoader(map[string]string{
		"shared.al": `context "ARCHITECTURE.md" as "system design"
rule "Use Go stdlib"
base_port = "8080"
unused_helper = prompt("Only used if imported caller wants it")
used_helper = prompt("Listen on :${base_port}")
`,
	})
	src := `type file "main.go"
import "shared.al"

function main:
    used_helper.proceed()
`
	prog, diags := CheckSource("entry.al", src, loader)
	if HasErrors(diags) {
		t.Fatalf("unexpected errors: %v", diags)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no warnings for unused imported prompt, got %v", diags)
	}
	if len(prog.Contexts) != 1 || prog.Contexts[0].Target != "ARCHITECTURE.md" {
		t.Fatalf("expected imported context, got %#v", prog.Contexts)
	}
	if len(prog.Rules) != 1 || prog.Rules[0] != "Use Go stdlib" {
		t.Fatalf("expected imported rule, got %#v", prog.Rules)
	}
	sec := prog.Items[0].(*SectionItem)
	ps := sec.Items[0].(*PromptStep)
	if ps.Instruction != "Listen on :8080" {
		t.Fatalf("expected interpolated imported prompt, got %q", ps.Instruction)
	}
}

func TestCheckerCircularImportError(t *testing.T) {
	loader := memLoader(map[string]string{
		"a.al": `import "b.al"`,
		"b.al": `import "a.al"`,
	})
	_, diags := CheckSource("entry.al", "type run\nimport \"a.al\"\n", loader)
	if !HasErrors(diags) {
		t.Fatalf("expected circular import error")
	}
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "circular import") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected circular import diagnostic, got %v", diags)
	}
}

func TestCheckerInterpolationAndWithExpectImmutability(t *testing.T) {
	src := `type file "main.go"
port = "8080"
base = prompt("Create handler on \${PORT} default ${port} with {json: true}")

function main:
    base.with("API.md").expect("200 OK").proceed("first")
    base.proceed("second")
`
	prog, diags := CheckSource("interp.al", src, nil)
	if HasErrors(diags) {
		t.Fatalf("unexpected errors: %v", diags)
	}
	sec := prog.Items[0].(*SectionItem)
	p1 := sec.Items[0].(*PromptStep)
	p2 := sec.Items[1].(*PromptStep)

	want := "Create handler on ${PORT} default 8080 with {json: true}"
	if p1.Instruction != want {
		t.Fatalf("p1 instruction mismatch: got %q, want %q", p1.Instruction, want)
	}
	if len(p1.Contexts) != 1 || p1.Contexts[0] != "API.md" {
		t.Fatalf("expected p1 context API.md, got %v", p1.Contexts)
	}
	if len(p1.Expectations) != 1 || p1.Expectations[0] != "200 OK" {
		t.Fatalf("expected p1 expectation 200 OK, got %v", p1.Expectations)
	}
	// Second proceed must NOT inherit p1's .with/.expect.
	if len(p2.Contexts) != 0 || len(p2.Expectations) != 0 {
		t.Fatalf("base prompt was mutated across calls: contexts=%v exps=%v", p2.Contexts, p2.Expectations)
	}
}

func TestCheckerUndefinedInterpolationError(t *testing.T) {
	src := `type run
prompt("Port is ${missing}").proceed()
`
	_, diags := CheckSource("undef.al", src, nil)
	if !HasErrors(diags) {
		t.Fatalf("expected error for undefined interpolation")
	}
}

func TestCheckerAddStmtSuccessAndIsolation(t *testing.T) {
	loader := memLoader(map[string]string{
		"sub/handler.al": `type file "internal/handler.go"
rule "Return JSON errors"
mux = prompt("Create handler")
function Handle:
    mux.proceed()
`,
	})
	src := `name "APP"
type run

step "Setup":
    prompt("Initialize go.mod").proceed()
    add("sub/handler.al")
    run "go test ./..."
`
	prog, diags := CheckSource("main.al", src, loader)
	if HasErrors(diags) {
		t.Fatalf("unexpected errors: %v", diags)
	}
	if len(diags) != 0 {
		t.Fatalf("expected no warnings, got %v", diags)
	}
	sec := prog.Items[0].(*SectionItem)
	if len(sec.Items) != 3 {
		t.Fatalf("expected 3 items in Setup step, got %d", len(sec.Items))
	}
	added, ok := sec.Items[1].(*AddedFileItem)
	if !ok {
		t.Fatalf("expected AddedFileItem at index 1, got %#v", sec.Items[1])
	}
	if added.TargetFile != "internal/handler.go" {
		t.Fatalf("unexpected target file: %q", added.TargetFile)
	}
	if len(added.Rules) != 1 || added.Rules[0] != "Return JSON errors" {
		t.Fatalf("unexpected added rules: %v", added.Rules)
	}
	if len(added.Items) != 1 {
		t.Fatalf("expected 1 function section inside added file, got %d", len(added.Items))
	}
}

func TestCheckerAddStmtErrors(t *testing.T) {
	loader := memLoader(map[string]string{
		"other_run.al": `type run
prompt("Bootstrap").proceed()
`,
		"valid_file.al": `type file "a.go"
prompt("Write a.go").proceed()
`,
	})

	// 1. add() inside type file is forbidden
	_, diags1 := CheckSource("bad1.al", "type file \"main.go\"\nadd(\"valid_file.al\")\n", loader)
	if !HasErrors(diags1) || !strings.Contains(diags1[0].Message, "only allowed when type is \"run\"") {
		t.Fatalf("expected add() forbidden in type file error, got %v", diags1)
	}

	// 2. add() targeting a type run file is forbidden
	_, diags2 := CheckSource("bad2.al", "type run\nadd(\"other_run.al\")\n", loader)
	if !HasErrors(diags2) {
		t.Fatalf("expected error when add() targets type run file")
	}
	found := false
	for _, d := range diags2 {
		if strings.Contains(d.Message, "requires a file of type \"file\"") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected type mismatch diagnostic for add(), got %v", diags2)
	}
}
