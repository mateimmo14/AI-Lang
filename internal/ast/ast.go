package ast

import "github.com/mateimmo14/AI-Lang/internal/token"

// Node is implemented by all AST nodes.
type Node interface {
	Pos() token.Position
}

// Stmt represents a statement in an AI-Lang program.
type Stmt interface {
	Node
	stmtNode()
}

// Expr represents an expression in an AI-Lang program.
type Expr interface {
	Node
	exprNode()
}

// Program is the root AST node for a single .al source file.
type Program struct {
	File  string
	Stmts []Stmt
}

// NameStmt sets the output Markdown filename: `name "UPDATE_DOCS"`.
type NameStmt struct {
	Position token.Position
	Value    Expr
}

func (s *NameStmt) Pos() token.Position { return s.Position }
func (s *NameStmt) stmtNode()           {}

// ParamStmt declares a CLI-overridable parameter: `param service` or `param port = "8080"`.
type ParamStmt struct {
	Position token.Position
	Name     string
	Default  Expr // nil when required
}

func (s *ParamStmt) Pos() token.Position { return s.Position }
func (s *ParamStmt) stmtNode()           {}

// TypeStmt sets the compilation mode: `type file "main.go"`, `type new file "main.go"`,
// `type edit file "main.go"`, or `type run`.
type TypeStmt struct {
	Position token.Position
	Mode     string // "file" or "run"
	Intent   string // "", "new", or "edit"
	Target   Expr   // nil when Mode == "run"
}

func (s *TypeStmt) Pos() token.Position { return s.Position }
func (s *TypeStmt) stmtNode()           {}

// ImportStmt imports another .al module: `import "shared.al"`.
type ImportStmt struct {
	Position token.Position
	Path     string
}

func (s *ImportStmt) Pos() token.Position { return s.Position }
func (s *ImportStmt) stmtNode()           {}

// AddStmt embeds a file-typed .al file inside a run-typed file: `add("main.al")`.
type AddStmt struct {
	Position token.Position
	Path     Expr
}

func (s *AddStmt) Pos() token.Position { return s.Position }
func (s *AddStmt) stmtNode()           {}

// ContextStmt declares a file/symbol/resource to read: `context "API.md" [as "spec"]`.
type ContextStmt struct {
	Position token.Position
	Target   Expr
	Note     Expr // optional
}

func (s *ContextStmt) Pos() token.Position { return s.Position }
func (s *ContextStmt) stmtNode()           {}

// RuleStmt declares an invariant or constraint: `rule "Use stdlib only"`.
type RuleStmt struct {
	Position token.Position
	Text     Expr
}

func (s *RuleStmt) Pos() token.Position { return s.Position }
func (s *RuleStmt) stmtNode()           {}

// EmbedStmt embeds a local file inline at compile time: `embed "API.md" [as "spec"] [lines 10-20]`.
type EmbedStmt struct {
	Position  token.Position
	Path      Expr
	Note      Expr // optional
	LineStart int  // optional 1-based start line (0 when unspecified)
	LineEnd   int  // optional 1-based inclusive end line (0 when unspecified)
	LineRange Expr // optional string expression e.g. lines "10-20"
}

func (s *EmbedStmt) Pos() token.Position { return s.Position }
func (s *EmbedStmt) stmtNode()           {}

// AvoidStmt declares a negative constraint: `avoid "Do not modify exported types"`.
type AvoidStmt struct {
	Position token.Position
	Text     Expr
}

func (s *AvoidStmt) Pos() token.Position { return s.Position }
func (s *AvoidStmt) stmtNode()           {}

// TemplateStmt defines a reusable parameterized step block: `template endpoint(method, path):`.
type TemplateStmt struct {
	Position token.Position
	Name     string
	Params   []string
	Body     []Stmt
}

func (s *TemplateStmt) Pos() token.Position { return s.Position }
func (s *TemplateStmt) stmtNode()           {}

// NoteStmt attaches guidance or rationale: `note "..."`.
type NoteStmt struct {
	Position token.Position
	Text     Expr
}

func (s *NoteStmt) Pos() token.Position { return s.Position }
func (s *NoteStmt) stmtNode()           {}

// RunStmt declares a shell command for the agent to run: `run "go test ./..."`.
type RunStmt struct {
	Position token.Position
	Command  Expr
}

func (s *RunStmt) Pos() token.Position { return s.Position }
func (s *RunStmt) stmtNode()           {}

// VerifyStmt declares an expected verification check: `verify "All tests pass"`.
type VerifyStmt struct {
	Position token.Position
	Check    Expr
}

func (s *VerifyStmt) Pos() token.Position { return s.Position }
func (s *VerifyStmt) stmtNode()           {}

// CodeStmt embeds verbatim code: `code "go":\n    ...` or `code "go" """..."""`.
type CodeStmt struct {
	Position token.Position
	Language Expr // optional
	Body     string
}

func (s *CodeStmt) Pos() token.Position { return s.Position }
func (s *CodeStmt) stmtNode()           {}

// FunctionStmt groups steps under a target function: `function main:`.
type FunctionStmt struct {
	Position token.Position
	Name     string
	Body     []Stmt
}

func (s *FunctionStmt) Pos() token.Position { return s.Position }
func (s *FunctionStmt) stmtNode()           {}

// StepStmt groups steps under a named phase: `step "Setup":`.
type StepStmt struct {
	Position token.Position
	Title    Expr
	Body     []Stmt
}

func (s *StepStmt) Pos() token.Position { return s.Position }
func (s *StepStmt) stmtNode()           {}

// IfStmt expresses conditional instructions: `if "..." : ... [else: ...]`.
type IfStmt struct {
	Position  token.Position
	Condition Expr
	Then      []Stmt
	Else      []Stmt
}

func (s *IfStmt) Pos() token.Position { return s.Position }
func (s *IfStmt) stmtNode()           {}

// ForStmt expresses iterative instructions: `for "each handler in internal/": ...`.
type ForStmt struct {
	Position token.Position
	Iterator Expr
	Body     []Stmt
}

func (s *ForStmt) Pos() token.Position { return s.Position }
func (s *ForStmt) stmtNode()           {}

// AssignStmt binds a variable name to an expression: `mux = prompt("...")`.
type AssignStmt struct {
	Position token.Position
	Name     string
	Value    Expr
}

func (s *AssignStmt) Pos() token.Position { return s.Position }
func (s *AssignStmt) stmtNode()           {}

// ExprStmt evaluates an expression as a statement: `mux.proceed()`.
type ExprStmt struct {
	Position token.Position
	Expr     Expr
}

func (s *ExprStmt) Pos() token.Position { return s.Position }
func (s *ExprStmt) stmtNode()           {}

// DoStmt is shorthand for immediately executing a prompt or deferred value:
// `do "add dark mode"` (equivalent to `prompt("add dark mode").proceed()`).
type DoStmt struct {
	Position token.Position
	Value    Expr
}

func (s *DoStmt) Pos() token.Position { return s.Position }
func (s *DoStmt) stmtNode()           {}

// StringLit is a string literal expression.
type StringLit struct {
	Position token.Position
	Value    string
}

func (e *StringLit) Pos() token.Position { return e.Position }
func (e *StringLit) exprNode()           {}

// IdentExpr references a bound variable.
type IdentExpr struct {
	Position token.Position
	Name     string
}

func (e *IdentExpr) Pos() token.Position { return e.Position }
func (e *IdentExpr) exprNode()           {}

// PromptExpr constructs a prompt value: `prompt("...")`.
type PromptExpr struct {
	Position token.Position
	Text     Expr
}

func (e *PromptExpr) Pos() token.Position { return e.Position }
func (e *PromptExpr) exprNode()           {}

// MethodCallExpr represents `<receiver>.<method>(args...)`.
type MethodCallExpr struct {
	Position token.Position
	Receiver Expr
	Method   string
	Args     []Expr
}

func (e *MethodCallExpr) Pos() token.Position { return e.Position }
func (e *MethodCallExpr) exprNode()           {}

// ConcatExpr represents `<left> + <right>`.
type ConcatExpr struct {
	Position token.Position
	Left     Expr
	Right    Expr
}

func (e *ConcatExpr) Pos() token.Position { return e.Position }
func (e *ConcatExpr) exprNode()           {}

// CallExpr represents `<name>(arg1, arg2, ...)`, used for calling templates.
type CallExpr struct {
	Position token.Position
	Name     string
	Args     []Expr
}

func (e *CallExpr) Pos() token.Position { return e.Position }
func (e *CallExpr) exprNode()           {}

// CodeExpr constructs a reusable verbatim code snippet value:
// `code "go":\n    ...` or `code "go" """..."""`.
type CodeExpr struct {
	Position token.Position
	Language Expr // optional
	Body     string
}

func (e *CodeExpr) Pos() token.Position { return e.Position }
func (e *CodeExpr) exprNode()           {}
