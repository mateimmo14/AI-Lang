package parser

import (
	"testing"

	"github.com/mateimmo14/AI-Lang/internal/ast"
)

func TestParseExample1(t *testing.T) {
	src := `type file "main.go"
mux = prompt("Set up a http.ServeMux to handle services, name it mux") # Declare a prompt as mux
function main: # functions do not take variables
    mux.proceed()
    setup_api = prompt("Read API.md and set up using the mux ServeMux")
    setup_api.proceed("inspect all of them")

     
    
`
	prog, errs := Parse("ex1.al", src)
	if len(errs) > 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(prog.Stmts) != 3 {
		t.Fatalf("expected 3 top-level statements, got %d", len(prog.Stmts))
	}

	ts, ok := prog.Stmts[0].(*ast.TypeStmt)
	if !ok || ts.Mode != "file" {
		t.Fatalf("expected TypeStmt(file), got %#v", prog.Stmts[0])
	}
	if _, ok := prog.Stmts[1].(*ast.AssignStmt); !ok {
		t.Fatalf("expected AssignStmt, got %#v", prog.Stmts[1])
	}
	fn, ok := prog.Stmts[2].(*ast.FunctionStmt)
	if !ok || fn.Name != "main" {
		t.Fatalf("expected FunctionStmt(main), got %#v", prog.Stmts[2])
	}
	if len(fn.Body) != 3 {
		t.Fatalf("expected 3 statements inside main, got %d", len(fn.Body))
	}
}

func TestParseExample2(t *testing.T) {
	src := `type run
setup_project = prompt("Make a Git project...")
`
	prog, errs := Parse("ex2.al", src)
	if len(errs) > 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(prog.Stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(prog.Stmts))
	}
	ts, ok := prog.Stmts[0].(*ast.TypeStmt)
	if !ok || ts.Mode != "run" || ts.Target != nil {
		t.Fatalf("expected TypeStmt(run), got %#v", prog.Stmts[0])
	}
}

func TestParseExample3(t *testing.T) {
	src := `name "UPDATE_DOCS"
type file "API.md"

prompt("Read the whole repo and update the API.md file").proceed()
`
	prog, errs := Parse("ex3.al", src)
	if len(errs) > 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(prog.Stmts) != 3 {
		t.Fatalf("expected 3 statements, got %d", len(prog.Stmts))
	}
	if _, ok := prog.Stmts[0].(*ast.NameStmt); !ok {
		t.Fatalf("expected NameStmt, got %#v", prog.Stmts[0])
	}
	es, ok := prog.Stmts[2].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt, got %#v", prog.Stmts[2])
	}
	mc, ok := es.Expr.(*ast.MethodCallExpr)
	if !ok || mc.Method != "proceed" {
		t.Fatalf("expected .proceed() call, got %#v", es.Expr)
	}
}

func TestParseAllConstructsAndAddStmt(t *testing.T) {
	src := `name "FULL"
type run
import "shared.al"
context "README.md" as "project overview"
rule "Keep things simple"

step "Build":
    add("http_server.al")
    prompt("Wire routes").with("API.md", "routes.go").expect("compiles").proceed("use stdlib")
    code "go":
        package main
        func helper() {}
    if "tests exist":
        run "go test ./..."
    else:
        note "Create unit tests first"
    for "each handler in internal/":
        verify "handler returns JSON errors"
`
	prog, errs := Parse("full.al", src)
	if len(errs) > 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	if len(prog.Stmts) != 6 {
		t.Fatalf("expected 6 top-level statements, got %d", len(prog.Stmts))
	}
	step, ok := prog.Stmts[5].(*ast.StepStmt)
	if !ok {
		t.Fatalf("expected StepStmt, got %#v", prog.Stmts[5])
	}
	if len(step.Body) != 5 {
		t.Fatalf("expected 5 statements in step, got %d", len(step.Body))
	}
	addStmt, ok := step.Body[0].(*ast.AddStmt)
	if !ok {
		t.Fatalf("expected AddStmt, got %#v", step.Body[0])
	}
	if lit, ok := addStmt.Path.(*ast.StringLit); !ok || lit.Value != "http_server.al" {
		t.Fatalf("unexpected AddStmt path: %#v", addStmt.Path)
	}
}

func TestParseDottedFunctionName(t *testing.T) {
	src := `type file "server.go"
function Server.Start:
    note "listen on :8080"
`
	prog, errs := Parse("fn.al", src)
	if len(errs) > 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	fn, ok := prog.Stmts[1].(*ast.FunctionStmt)
	if !ok || fn.Name != "Server.Start" {
		t.Fatalf("expected FunctionStmt(Server.Start), got %#v", prog.Stmts[1])
	}
}

func TestParseErrorsReportedCleanly(t *testing.T) {
	src := `type invalid
function :
    note "missing name"
`
	_, errs := Parse("bad.al", src)
	if len(errs) == 0 {
		t.Fatalf("expected parse errors, got none")
	}
}

func TestParseV02Constructs(t *testing.T) {
	src := `type new file "handler.go"
embed "schema.sql" as "Database schema"
embed "README.md"
avoid "Do not mutate global state"

template endpoint(method, path):
    prompt("Register ${method} ${path}").proceed()

template ping():
    verify "GET /ping returns 200"

function main:
    endpoint("GET", "/users")
    ping()
`
	prog, errs := Parse("v02.al", src)
	if len(errs) > 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	ts, ok := prog.Stmts[0].(*ast.TypeStmt)
	if !ok || ts.Mode != "file" || ts.Intent != "new" {
		t.Fatalf("expected TypeStmt(file, new), got %#v", prog.Stmts[0])
	}
	em1, ok := prog.Stmts[1].(*ast.EmbedStmt)
	if !ok || em1.Note == nil {
		t.Fatalf("expected EmbedStmt with note, got %#v", prog.Stmts[1])
	}
	em2, ok := prog.Stmts[2].(*ast.EmbedStmt)
	if !ok || em2.Note != nil {
		t.Fatalf("expected EmbedStmt without note, got %#v", prog.Stmts[2])
	}
	if _, ok := prog.Stmts[3].(*ast.AvoidStmt); !ok {
		t.Fatalf("expected AvoidStmt, got %#v", prog.Stmts[3])
	}
	tmpl, ok := prog.Stmts[4].(*ast.TemplateStmt)
	if !ok || tmpl.Name != "endpoint" || len(tmpl.Params) != 2 {
		t.Fatalf("expected TemplateStmt endpoint(2), got %#v", prog.Stmts[4])
	}
	fn := prog.Stmts[6].(*ast.FunctionStmt)
	es := fn.Body[0].(*ast.ExprStmt)
	call, ok := es.Expr.(*ast.CallExpr)
	if !ok || call.Name != "endpoint" || len(call.Args) != 2 {
		t.Fatalf("expected CallExpr endpoint(2), got %#v", es.Expr)
	}
}

func TestParseEditIntentAndDuplicateTemplateParamError(t *testing.T) {
	src := `type edit file "auth.go"
template dup(x, x):
    note "${x}"
`
	prog, errs := Parse("edit.al", src)
	if len(errs) == 0 {
		t.Fatalf("expected duplicate param error")
	}
	ts := prog.Stmts[0].(*ast.TypeStmt)
	if ts.Intent != "edit" {
		t.Fatalf("expected edit intent, got %q", ts.Intent)
	}
}

func TestParseParamStmt(t *testing.T) {
	src := `type new file "cmd/${service}/main.go"
param service
param port = "8080"
`
	prog, errs := Parse("param.al", src)
	if len(errs) > 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	p1, ok := prog.Stmts[1].(*ast.ParamStmt)
	if !ok || p1.Name != "service" || p1.Default != nil {
		t.Fatalf("expected required ParamStmt service, got %#v", prog.Stmts[1])
	}
	p2, ok := prog.Stmts[2].(*ast.ParamStmt)
	if !ok || p2.Name != "port" || p2.Default == nil {
		t.Fatalf("expected optional ParamStmt port with default, got %#v", prog.Stmts[2])
	}

	_, badErrs := Parse("badparam.al", "type run\nparam\n")
	if len(badErrs) == 0 {
		t.Fatalf("expected error for missing param name")
	}
}

func TestParseEmbedLineRanges(t *testing.T) {
	src := `type run
embed "handler.go" lines 10-20
embed "handler.go" lines 10-20 as "Handler slice"
embed "handler.go" as "After note" lines 5-8
embed "handler.go" line 12
embed "handler.go" lines "${span}"
`
	prog, errs := Parse("embed.al", src)
	if len(errs) > 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	e1 := prog.Stmts[1].(*ast.EmbedStmt)
	if e1.LineStart != 10 || e1.LineEnd != 20 || e1.Note != nil {
		t.Fatalf("unexpected e1: %+v", e1)
	}
	e2 := prog.Stmts[2].(*ast.EmbedStmt)
	if e2.LineStart != 10 || e2.LineEnd != 20 || e2.Note == nil {
		t.Fatalf("unexpected e2: %+v", e2)
	}
	e3 := prog.Stmts[3].(*ast.EmbedStmt)
	if e3.LineStart != 5 || e3.LineEnd != 8 || e3.Note == nil {
		t.Fatalf("unexpected e3: %+v", e3)
	}
	e4 := prog.Stmts[4].(*ast.EmbedStmt)
	if e4.LineStart != 12 || e4.LineEnd != 12 {
		t.Fatalf("unexpected e4: %+v", e4)
	}
	e5 := prog.Stmts[5].(*ast.EmbedStmt)
	if e5.LineRange == nil {
		t.Fatalf("expected LineRange expression on e5, got nil")
	}

	for _, bad := range []string{
		"type run\nembed \"a.go\" lines 20-10\n",
		"type run\nembed \"a.go\" lines 0-5\n",
		"type run\nembed \"a.go\" lines 10-\n",
	} {
		_, badErrs := Parse("bad.al", bad)
		if len(badErrs) == 0 {
			t.Fatalf("expected parse error for %q", bad)
		}
	}
}

func TestParseDoAndCodeAssignExpr(t *testing.T) {
	src := `type file "users.go"
json_err = code "go":
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusBadRequest)

function CreateUser:
    do "Decode and validate request"
    do """
        Handle validation
        and return error
    """
    json_err.proceed("use this whenever validation fails")
`
	prog, errs := Parse("users.al", src)
	if len(errs) > 0 {
		t.Fatalf("unexpected parse errors: %v", errs)
	}
	asgn, ok := prog.Stmts[1].(*ast.AssignStmt)
	if !ok || asgn.Name != "json_err" {
		t.Fatalf("expected AssignStmt json_err, got %#v", prog.Stmts[1])
	}
	ce, ok := asgn.Value.(*ast.CodeExpr)
	if !ok || ce.Body == "" {
		t.Fatalf("expected CodeExpr value, got %#v", asgn.Value)
	}

	fn := prog.Stmts[2].(*ast.FunctionStmt)
	if _, ok := fn.Body[0].(*ast.DoStmt); !ok {
		t.Fatalf("expected DoStmt at fn.Body[0], got %#v", fn.Body[0])
	}
	if _, ok := fn.Body[1].(*ast.DoStmt); !ok {
		t.Fatalf("expected DoStmt at fn.Body[1], got %#v", fn.Body[1])
	}
	es, ok := fn.Body[2].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt at fn.Body[2], got %#v", fn.Body[2])
	}
	if mc, ok := es.Expr.(*ast.MethodCallExpr); !ok || mc.Method != "proceed" {
		t.Fatalf("expected json_err.proceed(), got %#v", es.Expr)
	}
}
