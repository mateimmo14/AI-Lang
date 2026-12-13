package token

import "fmt"

// Position identifies a source location in an .al file.
type Position struct {
	File   string
	Line   int
	Column int
}

// String formats Position as file:line:column.
func (p Position) String() string {
	if p.File == "" {
		return fmt.Sprintf("%d:%d", p.Line, p.Column)
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
}

// Type represents the lexical token kind.
type Type int

const (
	ILLEGAL Type = iota
	EOF
	NEWLINE
	INDENT
	DEDENT

	IDENT
	INT
	STRING
	RAW_BLOCK

	ASSIGN // =
	COLON  // :
	DOT    // .
	COMMA  // ,
	LPAREN // (
	RPAREN // )
	PLUS   // +
	MINUS  // -

	// Keywords
	TYPE
	FILE
	RUN
	NAME
	IMPORT
	FUNCTION
	STEP
	PROMPT
	CONTEXT
	AS
	RULE
	NOTE
	VERIFY
	CODE
	IF
	ELSE
	FOR
	ADD
	EMBED
	AVOID
	TEMPLATE
	PARAM
	DO
)

var typeNames = map[Type]string{
	ILLEGAL:   "ILLEGAL",
	EOF:       "EOF",
	NEWLINE:   "NEWLINE",
	INDENT:    "INDENT",
	DEDENT:    "DEDENT",
	IDENT:     "IDENT",
	INT:       "INT",
	STRING:    "STRING",
	RAW_BLOCK: "RAW_BLOCK",
	ASSIGN:    "=",
	COLON:     ":",
	DOT:       ".",
	COMMA:     ",",
	LPAREN:    "(",
	RPAREN:    ")",
	PLUS:      "+",
	MINUS:     "-",
	TYPE:      "type",
	FILE:      "file",
	RUN:       "run",
	NAME:      "name",
	IMPORT:    "import",
	FUNCTION:  "function",
	STEP:      "step",
	PROMPT:    "prompt",
	CONTEXT:   "context",
	AS:        "as",
	RULE:      "rule",
	NOTE:      "note",
	VERIFY:    "verify",
	CODE:      "code",
	IF:       "if",
	ELSE:     "else",
	FOR:      "for",
	ADD:      "add",
	EMBED:    "embed",
	AVOID:    "avoid",
	TEMPLATE: "template",
	PARAM:    "param",
	DO:       "do",
}

// String returns a human-readable name for the token type.
func (t Type) String() string {
	if name, ok := typeNames[t]; ok {
		return name
	}
	return fmt.Sprintf("Token(%d)", int(t))
}

var keywords = map[string]Type{
	"type":     TYPE,
	"file":     FILE,
	"run":      RUN,
	"name":     NAME,
	"import":   IMPORT,
	"function": FUNCTION,
	"step":     STEP,
	"prompt":   PROMPT,
	"context":  CONTEXT,
	"as":       AS,
	"rule":     RULE,
	"note":     NOTE,
	"verify":   VERIFY,
	"code":     CODE,
	"if":       IF,
	"else":     ELSE,
	"for":      FOR,
	"add":      ADD,
	"embed":    EMBED,
	"avoid":    AVOID,
	"template": TEMPLATE,
	"param":    PARAM,
	"do":       DO,
}

// LookupIdent returns the keyword Type if ident is a reserved keyword, or IDENT otherwise.
func LookupIdent(ident string) Type {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

// Token holds a lexed token with its type, literal value, and source position.
type Token struct {
	Type    Type
	Literal string
	Pos     Position
}
