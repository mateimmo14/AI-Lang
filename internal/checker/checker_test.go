package checker

import (
	"fmt"
	"os"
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

func TestCheckerEmbedAvoidAndIntent(t *testing.T) {
	loader := memLoader(map[string]string{
		"shared.al": `embed "schema.sql" as "Database schema"
avoid "Never drop existing tables"
`,
		"schema.sql": "CREATE TABLE users (id INT PRIMARY KEY);\n",
		"snippet.go": "package main\n",
	})
	src := `type new file "internal/users.go"
import "shared.al"
avoid "Do not use global variables"

function main:
    avoid "Do not panic on invalid input"
    embed "snippet.go" as "Starter snippet"
`
	prog, diags := CheckSource("users.al", src, loader)
	if HasErrors(diags) {
		t.Fatalf("unexpected errors: %v", diags)
	}
	if prog.FileIntent != "new" {
		t.Fatalf("expected FileIntent 'new', got %q", prog.FileIntent)
	}
	if len(prog.Embeds) != 1 || prog.Embeds[0].Language != "sql" || !strings.Contains(prog.Embeds[0].Content, "CREATE TABLE users") {
		t.Fatalf("unexpected top-level Embeds: %#v", prog.Embeds)
	}
	if len(prog.Avoids) != 2 {
		t.Fatalf("expected 2 top-level Avoids, got %v", prog.Avoids)
	}
	sec := prog.Items[0].(*SectionItem)
	if _, ok := sec.Items[0].(*AvoidStep); !ok {
		t.Fatalf("expected AvoidStep, got %#v", sec.Items[0])
	}
	em, ok := sec.Items[1].(*EmbedStep)
	if !ok || em.Language != "go" || em.Content != "package main" {
		t.Fatalf("expected EmbedStep, got %#v", sec.Items[1])
	}
}

func TestCheckerEmbedMissingFileError(t *testing.T) {
	src := `type edit file "main.go"
embed "does_not_exist.md"
`
	prog, diags := CheckSource("m.al", src, memLoader(map[string]string{}))
	if prog.FileIntent != "edit" {
		t.Fatalf("expected FileIntent 'edit', got %q", prog.FileIntent)
	}
	if !HasErrors(diags) || !strings.Contains(diags[0].Message, "cannot embed") {
		t.Fatalf("expected embed error, got %v", diags)
	}
}

func TestCheckerAddGlobSortedAndErrors(t *testing.T) {
	loader := memLoader(map[string]string{
		"specs/b.al": `type file "b.go"
prompt("Build B").proceed()
`,
		"specs/a.al": `type new file "a.go"
prompt("Build A").proceed()
`,
		"specs/bad_run.al": `type run
prompt("Nope").proceed()
`,
	})
	globFn := func(pattern string) ([]string, error) {
		if pattern == "specs/*.al" {
			// Return unsorted to verify deterministic sorting.
			return []string{"specs/b.al", "specs/a.al"}, nil
		}
		if pattern == "empty/*.al" {
			return nil, nil
		}
		if pattern == "mixed/*.al" {
			return []string{"specs/a.al", "specs/bad_run.al"}, nil
		}
		return nil, fmt.Errorf("unexpected pattern %s", pattern)
	}

	prog, diags := CheckSourceWithGlob("master.al", "type run\nadd(\"specs/*.al\")\n", loader, globFn)
	if HasErrors(diags) {
		t.Fatalf("unexpected errors: %v", diags)
	}
	if len(prog.Items) != 2 {
		t.Fatalf("expected 2 added files, got %d", len(prog.Items))
	}
	first := prog.Items[0].(*AddedFileItem)
	second := prog.Items[1].(*AddedFileItem)
	if first.TargetFile != "a.go" || first.FileIntent != "new" || second.TargetFile != "b.go" {
		t.Fatalf("unexpected glob order or intents: %#v, %#v", first, second)
	}

	_, emptyDiags := CheckSourceWithGlob("master.al", "type run\nadd(\"empty/*.al\")\n", loader, globFn)
	if !HasErrors(emptyDiags) || !strings.Contains(emptyDiags[0].Message, "matched no files") {
		t.Fatalf("expected empty glob error, got %v", emptyDiags)
	}

	_, mixedDiags := CheckSourceWithGlob("master.al", "type run\nadd(\"mixed/*.al\")\n", loader, globFn)
	if !HasErrors(mixedDiags) {
		t.Fatalf("expected error when glob matches type run file")
	}
}

func TestCheckerTemplatesAndErrors(t *testing.T) {
	loader := memLoader(map[string]string{
		"tmpls.al": `template endpoint(method, path, base_prompt):
    base_prompt.with("API.md").proceed("Wire ${method} ${path}")
    verify "${method} ${path} returns JSON"
`,
	})
	src := `type file "main.go"
import "tmpls.al"

base = prompt("Register route on mux")

function main:
    endpoint("GET", "/users", base)
    endpoint("POST", "/users", base)
`
	prog, diags := CheckSource("app.al", src, loader)
	if HasErrors(diags) {
		t.Fatalf("unexpected errors: %v", diags)
	}
	if len(diags) != 0 {
		t.Fatalf("expected zero warnings (base.proceed() was called inside template), got %v", diags)
	}
	sec := prog.Items[0].(*SectionItem)
	if len(sec.Items) != 4 {
		t.Fatalf("expected 4 expanded items in main, got %d", len(sec.Items))
	}
	p1 := sec.Items[0].(*PromptStep)
	if p1.Further != "Wire GET /users" || len(p1.Contexts) != 1 {
		t.Fatalf("unexpected p1: %#v", p1)
	}
	v2 := sec.Items[3].(*VerifyStep)
	if v2.Check != "POST /users returns JSON" {
		t.Fatalf("unexpected v2: %#v", v2)
	}

	// Arity mismatch
	_, errArity := CheckSource("bad.al", "type run\ntemplate t(a):\n    note \"${a}\"\nt(\"x\", \"y\")\n", nil)
	if !HasErrors(errArity) || !strings.Contains(errArity[0].Message, "expects 1 argument") {
		t.Fatalf("expected arity mismatch error, got %v", errArity)
	}

	// Recursive template
	_, errRec := CheckSource("rec.al", "type run\ntemplate a():\n    b()\ntemplate b():\n    a()\na()\n", nil)
	if !HasErrors(errRec) || !strings.Contains(errRec[0].Message, "recursive template expansion") {
		t.Fatalf("expected recursion error, got %v", errRec)
	}
}

func TestCheckerParamsAndVars(t *testing.T) {
	src := `type new file "cmd/${service}/main.go"
param service
param port = "8080"

function main:
    prompt("Listen on :${port} for ${service}").proceed()
`
	// 1. Missing required param
	_, diagsMissing := CheckSourceWithOptions("svc.al", src, CheckOptions{})
	if !HasErrors(diagsMissing) || !strings.Contains(diagsMissing[0].Message, "missing required param \"service\"") {
		t.Fatalf("expected missing required param error, got %v", diagsMissing)
	}

	// 2. Satisfied required param + default port
	progDef, diagsDef := CheckSourceWithOptions("svc.al", src, CheckOptions{
		Vars: map[string]string{"service": "billing"},
	})
	if HasErrors(diagsDef) {
		t.Fatalf("unexpected errors: %v", diagsDef)
	}
	if progDef.TargetFile != "cmd/billing/main.go" {
		t.Fatalf("unexpected target file: %q", progDef.TargetFile)
	}
	sec := progDef.Items[0].(*SectionItem)
	ps := sec.Items[0].(*PromptStep)
	if ps.Instruction != "Listen on :8080 for billing" {
		t.Fatalf("unexpected instruction: %q", ps.Instruction)
	}

	// 3. Overridden optional param
	progOver, diagsOver := CheckSourceWithOptions("svc.al", src, CheckOptions{
		Vars: map[string]string{"service": "auth", "port": "9090"},
	})
	if HasErrors(diagsOver) {
		t.Fatalf("unexpected errors: %v", diagsOver)
	}
	secOver := progOver.Items[0].(*SectionItem)
	psOver := secOver.Items[0].(*PromptStep)
	if psOver.Instruction != "Listen on :9090 for auth" {
		t.Fatalf("unexpected overridden instruction: %q", psOver.Instruction)
	}

	// 4. Unknown --var
	_, diagsUnk := CheckSourceWithOptions("svc.al", src, CheckOptions{
		Vars: map[string]string{"service": "auth", "bogus": "123"},
	})
	if !HasErrors(diagsUnk) || !strings.Contains(diagsUnk[0].Message, "unknown --var \"bogus\"") {
		t.Fatalf("expected unknown --var error, got %v", diagsUnk)
	}

	// 5. Param declared in added child file is accepted as known --var
	loader := memLoader(map[string]string{
		"child.al": "type file \"${pkg}/file.go\"\nparam pkg\nprompt(\"Build ${pkg}\").proceed()\n",
	})
	_, diagsChild := CheckSourceWithOptions("parent.al", "type run\nadd(\"child.al\")\n", CheckOptions{
		Loader: loader,
		Vars:   map[string]string{"pkg": "orders"},
	})
	if HasErrors(diagsChild) {
		t.Fatalf("unexpected errors with child param: %v", diagsChild)
	}
}

func TestCheckerVerifyPaths(t *testing.T) {
	existing := map[string]bool{
		"API.md":          true,
		"existing_new.go": true,
		"internal/app.go": true,
	}
	statFn := func(path string) (os.FileInfo, error) {
		if existing[path] {
			return nil, nil
		}
		return nil, os.ErrNotExist
	}

	// 1. Valid edit target + valid context -> clean
	_, diagsOK := CheckSourceWithOptions("ok.al", "type edit file \"internal/app.go\"\ncontext \"API.md\"\n", CheckOptions{
		Stat:        statFn,
		VerifyPaths: true,
	})
	if len(diagsOK) != 0 {
		t.Fatalf("expected zero diagnostics, got %v", diagsOK)
	}

	// 2. Missing context -> error
	_, diagsCtx := CheckSourceWithOptions("badctx.al", "type run\ncontext \"MISSING.md\"\n", CheckOptions{
		Stat:        statFn,
		VerifyPaths: true,
	})
	if !HasErrors(diagsCtx) || !strings.Contains(diagsCtx[0].Message, "context path \"MISSING.md\" does not exist") {
		t.Fatalf("expected missing context error, got %v", diagsCtx)
	}

	// 3. Missing edit target -> error
	_, diagsEdit := CheckSourceWithOptions("badedit.al", "type edit file \"nope.go\"\n", CheckOptions{
		Stat:        statFn,
		VerifyPaths: true,
	})
	if !HasErrors(diagsEdit) || !strings.Contains(diagsEdit[0].Message, "edit target \"nope.go\" does not exist") {
		t.Fatalf("expected missing edit target error, got %v", diagsEdit)
	}

	// 4. Existing new target -> warning (not error)
	_, diagsNew := CheckSourceWithOptions("warnnew.al", "type new file \"existing_new.go\"\n", CheckOptions{
		Stat:        statFn,
		VerifyPaths: true,
	})
	if HasErrors(diagsNew) || len(diagsNew) != 1 || diagsNew[0].Severity != "warning" {
		t.Fatalf("expected 1 warning for existing new target, got %v", diagsNew)
	}
}

func TestCheckerEmbedLineRangesAndDependencies(t *testing.T) {
	handlerCode := strings.Join([]string{
		"package handlers",
		"",
		"func One() {}",
		"func Two() {}",
		"func Three() {}",
		"func Four() {}",
	}, "\n") + "\n"

	loader := memLoader(map[string]string{
		"shared.al":  "embed \"handler.go\" lines 3-5 as \"Shared slice\"\n",
		"child.al":   "type file \"out.go\"\nembed \"handler.go:4\"\n",
		"handler.go": handlerCode,
	})

	src := `type run
param span = "3-4"
import "shared.al"
embed "handler.go:1-2" as "Header"
step "Inspect":
    embed "handler.go" lines ${span_var}
    embed "handler.go" line 6
add("child.al")
`
	src = strings.ReplaceAll(src, "${span_var}", "span")

	prog, diags := CheckSource("main.al", src, loader)
	if HasErrors(diags) {
		t.Fatalf("unexpected errors: %v", diags)
	}

	if len(prog.Embeds) != 2 {
		t.Fatalf("expected 2 top-level embeds, got %d", len(prog.Embeds))
	}
	if prog.Embeds[0].StartLine != 3 || prog.Embeds[0].EndLine != 5 || prog.Embeds[0].Content != "func One() {}\nfunc Two() {}\nfunc Three() {}" {
		t.Fatalf("unexpected shared embed: %#v", prog.Embeds[0])
	}
	if prog.Embeds[1].Path != "handler.go" || prog.Embeds[1].Language != "go" || prog.Embeds[1].StartLine != 1 || prog.Embeds[1].EndLine != 2 || prog.Embeds[1].Content != "package handlers\n" {
		t.Fatalf("unexpected colon embed: %#v", prog.Embeds[1])
	}

	sec := prog.Items[0].(*SectionItem)
	es1 := sec.Items[0].(*EmbedStep)
	if es1.StartLine != 3 || es1.EndLine != 4 || es1.Content != "func One() {}\nfunc Two() {}" {
		t.Fatalf("unexpected interpolated lines embed step: %#v", es1)
	}
	es2 := sec.Items[1].(*EmbedStep)
	if es2.StartLine != 6 || es2.EndLine != 6 || es2.Content != "func Four() {}" {
		t.Fatalf("unexpected single line embed step: %#v", es2)
	}

	added := prog.Items[1].(*AddedFileItem)
	if len(added.Embeds) != 1 || added.Embeds[0].Content != "func Two() {}" {
		t.Fatalf("unexpected added child embed: %#v", added.Embeds)
	}

	// Verify Dependencies includes entry, imported, embedded, and added files.
	depMap := make(map[string]bool)
	for _, d := range prog.Dependencies {
		depMap[d] = true
	}
	for _, wantDep := range []string{"main.al", "shared.al", "handler.go", "child.al"} {
		if !depMap[wantDep] {
			t.Fatalf("expected %q in Dependencies %v", wantDep, prog.Dependencies)
		}
	}

	// Error cases: out of bounds, inverted colon range, and conflicting range syntax.
	for _, tc := range []struct {
		src     string
		wantMsg string
	}{
		{"type run\nembed \"handler.go\" lines 5-10\n", "out of bounds"},
		{"type run\nembed \"handler.go:5-2\"\n", "cannot exceed end line"},
		{"type run\nembed \"handler.go:1-2\" lines 3-4\n", "cannot specify line range in both"},
	} {
		_, errDiags := CheckSource("err.al", tc.src, loader)
		if !HasErrors(errDiags) || !strings.Contains(errDiags[0].Message, tc.wantMsg) {
			t.Fatalf("for %q: expected error containing %q, got %v", tc.src, tc.wantMsg, errDiags)
		}
	}
}

func TestCheckerDoAndDeferredCodeSnippets(t *testing.T) {
	loader := memLoader(map[string]string{
		"snippets.al": `shared_err = code "go":
    http.Error(w, "unauthorized", http.StatusUnauthorized)
`,
	})

	src := `type file "users.go"
import "snippets.al"

json_err = code "go":
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusBadRequest)
    json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})

deferred_p = prompt("Audit request fields")

function CreateUser:
    do "add dark mode"
    do deferred_p
    json_err.with("API.md").expect("Returns 400 JSON").proceed("use this whenever validation fails")
    shared_err.proceed("use when token is missing")
    do json_err
`

	prog, diags := CheckSource("users.al", src, loader)
	if HasErrors(diags) || len(diags) != 0 {
		t.Fatalf("expected zero diagnostics, got %v", diags)
	}

	// Only CreateUser SectionItem should be at top level (deferred slots suppressed because proceeded).
	if len(prog.Items) != 1 {
		t.Fatalf("expected 1 top-level item (CreateUser), got %d: %#v", len(prog.Items), prog.Items)
	}
	sec := prog.Items[0].(*SectionItem)
	if len(sec.Items) != 5 {
		t.Fatalf("expected 5 items inside CreateUser, got %d", len(sec.Items))
	}

	p0 := sec.Items[0].(*PromptStep)
	if p0.Instruction != "add dark mode" {
		t.Fatalf("unexpected do prompt: %#v", p0)
	}
	p1 := sec.Items[1].(*PromptStep)
	if p1.Instruction != "Audit request fields" {
		t.Fatalf("unexpected do deferred_p: %#v", p1)
	}
	c2 := sec.Items[2].(*CodeStep)
	if c2.Language != "go" || c2.Further != "use this whenever validation fails" || len(c2.Contexts) != 1 || len(c2.Expectations) != 1 {
		t.Fatalf("unexpected json_err CodeStep: %#v", c2)
	}
	c3 := sec.Items[3].(*CodeStep)
	if c3.Further != "use when token is missing" || !strings.Contains(c3.Body, "http.Error") {
		t.Fatalf("unexpected shared_err CodeStep: %#v", c3)
	}
	c4 := sec.Items[4].(*CodeStep)
	if !strings.Contains(c4.Body, "StatusBadRequest") {
		t.Fatalf("unexpected do json_err CodeStep: %#v", c4)
	}

	// Un-proceeded code variable in entry file emits a warning and materializes in place.
	warnProg, warnDiags := CheckSource("warn.al", "type file \"a.go\"\nsnip = code \"go\":\n    println(1)\n", nil)
	if HasErrors(warnDiags) || len(warnDiags) != 1 || warnDiags[0].Severity != "warning" {
		t.Fatalf("expected 1 warning for un-proceeded code snippet, got %v", warnDiags)
	}
	if len(warnProg.Items) != 1 {
		t.Fatalf("expected 1 materialized CodeStep, got %d", len(warnProg.Items))
	}

	// `do ""` error
	_, emptyDo := CheckSource("emptydo.al", "type run\ndo \"   \"\n", nil)
	if !HasErrors(emptyDo) {
		t.Fatalf("expected error for empty do instruction")
	}
}
