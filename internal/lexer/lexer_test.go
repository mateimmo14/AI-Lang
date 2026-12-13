package lexer

import (
	"strings"
	"testing"

	"github.com/mateimmo14/AI-Lang/internal/token"
)

func TestLexerExample1WithBlankWhitespaceLines(t *testing.T) {
	src := `type file "main.go"
mux = prompt("Set up a http.ServeMux to handle services, name it mux") # Declare a prompt
function main: # comment on header
    mux.proceed()
    setup_api = prompt("Read API.md")
    setup_api.proceed("inspect internal")

     
    
`
	toks, err := Tokenize("test.al", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var types []token.Type
	for _, tok := range toks {
		types = append(types, tok.Type)
	}

	// Verify INDENT and DEDENT are balanced.
	indents := 0
	dedents := 0
	for _, tp := range types {
		if tp == token.INDENT {
			indents++
		}
		if tp == token.DEDENT {
			dedents++
		}
	}
	if indents != 1 || dedents != 1 {
		t.Fatalf("expected 1 INDENT and 1 DEDENT, got %d INDENT and %d DEDENT; tokens=%v", indents, dedents, types)
	}
}

func TestLexerTripleQuotedAndMultilineParens(t *testing.T) {
	src := `p = prompt(
    """
    line one
    line two
    """
)
`
	toks, err := Tokenize("multi.al", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var strTok *token.Token
	for i := range toks {
		if toks[i].Type == token.STRING {
			strTok = &toks[i]
			break
		}
	}
	if strTok == nil {
		t.Fatalf("expected STRING token")
	}
	if !strings.Contains(strTok.Literal, "line one") || !strings.Contains(strTok.Literal, "line two") {
		t.Fatalf("unexpected triple-quoted string literal: %q", strTok.Literal)
	}
}

func TestLexerRawCodeBlock(t *testing.T) {
	src := `function main:
    code "go":
        package main

        // Go comment with # and { } "quotes"
        func main() {
            println("ok")
        }
    verify "compiles cleanly"
step "after":
    note "done"
`
	toks, err := Tokenize("code.al", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var raw string
	foundRaw := false
	for _, tok := range toks {
		if tok.Type == token.RAW_BLOCK {
			raw = tok.Literal
			foundRaw = true
			break
		}
	}
	if !foundRaw {
		t.Fatalf("expected RAW_BLOCK token")
	}

	want := "package main\n\n// Go comment with # and { } \"quotes\"\nfunc main() {\n    println(\"ok\")\n}"
	if raw != want {
		t.Fatalf("raw block mismatch:\ngot:\n%q\nwant:\n%q", raw, want)
	}

	// Ensure INDENT/DEDENT are balanced after raw block.
	indents, dedents := 0, 0
	for _, tok := range toks {
		if tok.Type == token.INDENT {
			indents++
		} else if tok.Type == token.DEDENT {
			dedents++
		}
	}
	if indents != 2 || dedents != 2 {
		t.Fatalf("expected 2 INDENT and 2 DEDENT, got %d / %d", indents, dedents)
	}
}

func TestLexerInconsistentDedentError(t *testing.T) {
	src := `function main:
    note "a"
  note "bad dedent"
`
	_, err := Tokenize("bad.al", src)
	if err == nil {
		t.Fatalf("expected inconsistent dedent error, got nil")
	}
	if !strings.Contains(err.Error(), "inconsistent dedent") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestLexerPreservesEscapedInterpolation(t *testing.T) {
	src := `s = "literal \${port} and real ${port}"`
	toks, err := Tokenize("esc.al", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, tok := range toks {
		if tok.Type == token.STRING {
			if tok.Literal != `literal \${port} and real ${port}` {
				t.Fatalf("unexpected literal: %q", tok.Literal)
			}
			return
		}
	}
	t.Fatalf("expected STRING token")
}

func TestLexerEmbedLineRangeTokens(t *testing.T) {
	src := `embed "handler.go" lines 10-20 as "Handler"`
	toks, err := Tokenize("embed.al", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []token.Type{
		token.EMBED,
		token.STRING,
		token.IDENT,
		token.INT,
		token.MINUS,
		token.INT,
		token.AS,
		token.STRING,
		token.NEWLINE,
		token.EOF,
	}
	if len(toks) != len(want) {
		t.Fatalf("expected %d tokens, got %d: %+v", len(want), len(toks), toks)
	}
	for i, w := range want {
		if toks[i].Type != w {
			t.Fatalf("token[%d] = %s (%q), want %s", i, toks[i].Type, toks[i].Literal, w)
		}
	}
	if toks[2].Literal != "lines" || toks[3].Literal != "10" || toks[5].Literal != "20" {
		t.Fatalf("unexpected token literals: %+v", toks)
	}
}

func TestLexerDoMultilineTripleAndCodeAssign(t *testing.T) {
	// 1. `do` keyword
	doToks, err := Tokenize("do.al", "do 'add dark mode'\n")
	if err != nil {
		t.Fatalf("do tokenize error: %v", err)
	}
	if doToks[0].Type != token.DO || doToks[1].Type != token.STRING || doToks[1].Literal != "add dark mode" {
		t.Fatalf("unexpected do tokens: %+v", doToks)
	}

	// 2. Triple-quoted dedenting inside indented block + blank line preservation + single-line untouched
	multiSrc := `function main:
    do """
        First line

            Indented sub-line
        Last line
        """
    s = """  keep spaces  """
`
	mToks, err := Tokenize("multi.al", multiSrc)
	if err != nil {
		t.Fatalf("multi tokenize error: %v", err)
	}
	var strs []string
	for _, tok := range mToks {
		if tok.Type == token.STRING {
			strs = append(strs, tok.Literal)
		}
	}
	if len(strs) != 2 {
		t.Fatalf("expected 2 strings, got %d: %#v", len(strs), strs)
	}
	wantMulti := "First line\n\n    Indented sub-line\nLast line"
	if strs[0] != wantMulti {
		t.Fatalf("triple-quoted dedent mismatch:\ngot:\n%q\nwant:\n%q", strs[0], wantMulti)
	}
	if strs[1] != "  keep spaces  " {
		t.Fatalf("single-line triple quote altered: %q", strs[1])
	}

	// 3. Assigned `code` raw blocks at top-level and inside indented block
	assignSrc := `json_err = code "go":
    w.WriteHeader(400)
    return

function CreateUser:
    local_err = code "go":
        return nil
`
	aToks, err := Tokenize("assign.al", assignSrc)
	if err != nil {
		t.Fatalf("assign code tokenize error: %v", err)
	}
	rawCount := 0
	for _, tok := range aToks {
		if tok.Type == token.RAW_BLOCK {
			rawCount++
		}
	}
	if rawCount != 2 {
		t.Fatalf("expected 2 RAW_BLOCK tokens, got %d (%+v)", rawCount, aToks)
	}
}
