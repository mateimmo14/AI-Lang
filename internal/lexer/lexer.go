package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mateimmo14/AI-Lang/internal/token"
)

// Lexer tokenizes an AI-Lang source file with Python-style indentation tracking.
type Lexer struct {
	file string
	src  string
	pos  int // current byte offset in src
	line int // 1-based current line
	col  int // 1-based current column

	indentStack []int
	parenDepth  int
	atLineStart bool

	// Per-line tracking for raw `code` blocks
	lineIndent          int
	lineFirstToken      bool
	lineStartedWithCode bool

	pending []token.Token
	lastTok token.Type
	eofSent bool
}

// New creates a Lexer for the given file name and source text.
func New(file, src string) *Lexer {
	normalized := strings.ReplaceAll(src, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	return &Lexer{
		file:        file,
		src:         normalized,
		pos:         0,
		line:        1,
		col:         1,
		indentStack: []int{0},
		atLineStart: true,
		lastTok:     token.ILLEGAL,
	}
}

// Tokenize lexes the entire source into a slice of tokens ending with EOF.
// If any ILLEGAL token is encountered, it returns the tokens up to that point
// along with a descriptive error.
func Tokenize(file, src string) ([]token.Token, error) {
	l := New(file, src)
	var toks []token.Token
	for {
		tok := l.NextToken()
		toks = append(toks, tok)
		if tok.Type == token.ILLEGAL {
			return toks, fmt.Errorf("%s: %s", tok.Pos, tok.Literal)
		}
		if tok.Type == token.EOF {
			return toks, nil
		}
	}
}

func (l *Lexer) curPos() token.Position {
	return token.Position{File: l.file, Line: l.line, Column: l.col}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.src[l.pos:])
	return r
}

func (l *Lexer) peekAt(byteOffset int) rune {
	idx := l.pos + byteOffset
	if idx >= len(l.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.src[idx:])
	return r
}

func (l *Lexer) advance() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	r, w := utf8.DecodeRuneInString(l.src[l.pos:])
	l.pos += w
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func (l *Lexer) emit(tok token.Token) token.Token {
	l.lastTok = tok.Type
	return tok
}

func (l *Lexer) errorToken(pos token.Position, msg string) token.Token {
	return l.emit(token.Token{Type: token.ILLEGAL, Literal: msg, Pos: pos})
}

// NextToken returns the next token from the input stream.
func (l *Lexer) NextToken() token.Token {
	if len(l.pending) > 0 {
		tok := l.pending[0]
		l.pending = l.pending[1:]
		return l.emit(tok)
	}

	if l.eofSent {
		return token.Token{Type: token.EOF, Pos: l.curPos()}
	}

	for {
		// Handle line-start indentation when not inside parentheses.
		if l.atLineStart && l.parenDepth == 0 {
			if tok, ok := l.processLineStart(); ok {
				return tok
			}
			// processLineStart may queue tokens or reach EOF.
			if len(l.pending) > 0 {
				tok := l.pending[0]
				l.pending = l.pending[1:]
				return l.emit(tok)
			}
			if l.pos >= len(l.src) {
				return l.finishEOF()
			}
		}

		// Skip horizontal whitespace (and newlines inside parens).
		for l.pos < len(l.src) {
			r := l.peek()
			if r == ' ' || r == '\t' {
				l.advance()
				continue
			}
			if r == '\n' && l.parenDepth > 0 {
				l.advance()
				continue
			}
			if r == '#' {
				for l.pos < len(l.src) && l.peek() != '\n' {
					l.advance()
				}
				continue
			}
			break
		}

		if l.pos >= len(l.src) {
			return l.finishEOF()
		}

		r := l.peek()
		if r == '\n' {
			pos := l.curPos()
			l.advance()
			l.atLineStart = true
			l.lineStartedWithCode = false
			if l.lastTok != token.NEWLINE && l.lastTok != token.INDENT && l.lastTok != token.DEDENT && l.lastTok != token.ILLEGAL {
				return l.emit(token.Token{Type: token.NEWLINE, Literal: "\n", Pos: pos})
			}
			continue
		}

		pos := l.curPos()
		switch r {
		case '=':
			l.advance()
			l.lineFirstToken = false
			return l.emit(token.Token{Type: token.ASSIGN, Literal: "=", Pos: pos})
		case '.':
			l.advance()
			l.lineFirstToken = false
			return l.emit(token.Token{Type: token.DOT, Literal: ".", Pos: pos})
		case ',':
			l.advance()
			l.lineFirstToken = false
			return l.emit(token.Token{Type: token.COMMA, Literal: ",", Pos: pos})
		case '+':
			l.advance()
			l.lineFirstToken = false
			return l.emit(token.Token{Type: token.PLUS, Literal: "+", Pos: pos})
		case '-':
			l.advance()
			l.lineFirstToken = false
			return l.emit(token.Token{Type: token.MINUS, Literal: "-", Pos: pos})
		case '(':
			l.advance()
			l.parenDepth++
			l.lineFirstToken = false
			return l.emit(token.Token{Type: token.LPAREN, Literal: "(", Pos: pos})
		case ')':
			l.advance()
			if l.parenDepth > 0 {
				l.parenDepth--
			}
			l.lineFirstToken = false
			return l.emit(token.Token{Type: token.RPAREN, Literal: ")", Pos: pos})
		case ':':
			l.advance()
			l.lineFirstToken = false
			if l.lineStartedWithCode && l.parenDepth == 0 && l.restOfLineIsBlankOrComment() {
				l.consumeRestOfLine()
				blockPos := l.curPos()
				raw := l.readRawBlock(l.lineIndent)
				l.atLineStart = true
				l.lineStartedWithCode = false
				l.pending = append(l.pending,
					token.Token{Type: token.RAW_BLOCK, Literal: raw, Pos: blockPos},
					token.Token{Type: token.NEWLINE, Literal: "\n", Pos: l.curPos()},
				)
			}
			return l.emit(token.Token{Type: token.COLON, Literal: ":", Pos: pos})
		case '"', '\'':
			l.lineFirstToken = false
			tok := l.readString()
			return l.emit(tok)
		default:
			if isIdentStart(r) {
				tok := l.readIdent()
				if tok.Type == token.CODE && l.parenDepth == 0 && (l.lineFirstToken || l.lastTok == token.ASSIGN) {
					l.lineStartedWithCode = true
				}
				l.lineFirstToken = false
				return l.emit(tok)
			}
			if r >= '0' && r <= '9' {
				l.lineFirstToken = false
				return l.emit(l.readInt())
			}
			l.advance()
			return l.errorToken(pos, fmt.Sprintf("unexpected character %q", r))
		}
	}
}

// processLineStart skips blank/comment lines and handles INDENT/DEDENT at the
// start of the next non-blank line. Returns (tok, true) if an immediate error or
// single token should be returned; otherwise queues INDENT/DEDENT into pending.
func (l *Lexer) processLineStart() (token.Token, bool) {
	for l.pos < len(l.src) {
		lineStartPos := l.curPos()
		indent := 0
		for l.pos < len(l.src) {
			r := l.peek()
			if r == ' ' {
				indent++
				l.advance()
			} else if r == '\t' {
				indent += 4
				l.advance()
			} else {
				break
			}
		}

		// Blank line or comment-only line: ignore completely for indentation.
		r := l.peek()
		if r == '\n' {
			l.advance()
			continue
		}
		if r == '#' {
			for l.pos < len(l.src) && l.peek() != '\n' {
				l.advance()
			}
			if l.peek() == '\n' {
				l.advance()
			}
			continue
		}
		if r == 0 {
			return token.Token{}, false
		}

		// Non-blank line found.
		l.atLineStart = false
		l.lineIndent = indent
		l.lineFirstToken = true
		l.lineStartedWithCode = false

		top := l.indentStack[len(l.indentStack)-1]
		if indent > top {
			l.indentStack = append(l.indentStack, indent)
			l.pending = append(l.pending, token.Token{
				Type:    token.INDENT,
				Literal: "",
				Pos:     lineStartPos,
			})
		} else if indent < top {
			for len(l.indentStack) > 1 && indent < l.indentStack[len(l.indentStack)-1] {
				l.indentStack = l.indentStack[:len(l.indentStack)-1]
				l.pending = append(l.pending, token.Token{
					Type:    token.DEDENT,
					Literal: "",
					Pos:     lineStartPos,
				})
			}
			if l.indentStack[len(l.indentStack)-1] != indent {
				return l.errorToken(lineStartPos, fmt.Sprintf("inconsistent dedent to column %d", indent)), true
			}
		}
		return token.Token{}, false
	}
	return token.Token{}, false
}

func (l *Lexer) finishEOF() token.Token {
	if l.lastTok != token.NEWLINE && l.lastTok != token.INDENT && l.lastTok != token.DEDENT && l.lastTok != token.ILLEGAL {
		l.pending = append(l.pending, token.Token{
			Type:    token.NEWLINE,
			Literal: "",
			Pos:     l.curPos(),
		})
	}
	for len(l.indentStack) > 1 {
		l.indentStack = l.indentStack[:len(l.indentStack)-1]
		l.pending = append(l.pending, token.Token{
			Type:    token.DEDENT,
			Literal: "",
			Pos:     l.curPos(),
		})
	}
	l.pending = append(l.pending, token.Token{
		Type:    token.EOF,
		Literal: "",
		Pos:     l.curPos(),
	})
	l.eofSent = true
	tok := l.pending[0]
	l.pending = l.pending[1:]
	return l.emit(tok)
}

func (l *Lexer) restOfLineIsBlankOrComment() bool {
	offset := 0
	for {
		idx := l.pos + offset
		if idx >= len(l.src) {
			return true
		}
		r, w := utf8.DecodeRuneInString(l.src[idx:])
		if r == ' ' || r == '\t' {
			offset += w
			continue
		}
		if r == '\n' || r == '#' {
			return true
		}
		return false
	}
}

func (l *Lexer) consumeRestOfLine() {
	for l.pos < len(l.src) && l.peek() != '\n' {
		l.advance()
	}
	if l.peek() == '\n' {
		l.advance()
	}
}

// readRawBlock captures lines whose indentation is strictly greater than baseIndent
// (plus any blank lines interleaved within the block), strips trailing blank lines
// and the minimum common indentation prefix, and returns the raw text.
func (l *Lexer) readRawBlock(baseIndent int) string {
	type rawLine struct {
		blank  bool
		indent int
		text   string // line content with leading tabs expanded to 4 spaces
	}

	var lines []rawLine
	for l.pos < len(l.src) {
		// Inspect leading whitespace without advancing past a dedented line.
		scanIdx := l.pos
		indent := 0
		var expanded strings.Builder
		for scanIdx < len(l.src) {
			r, w := utf8.DecodeRuneInString(l.src[scanIdx:])
			if r == ' ' {
				indent++
				expanded.WriteByte(' ')
				scanIdx += w
			} else if r == '\t' {
				indent += 4
				expanded.WriteString("    ")
				scanIdx += w
			} else {
				break
			}
		}

		isBlank := scanIdx >= len(l.src) || l.src[scanIdx] == '\n'
		if !isBlank && indent <= baseIndent {
			// Stop before consuming this dedented line.
			break
		}

		// Consume this line through '\n' (or EOF).
		var rawRest strings.Builder
		for l.pos < scanIdx {
			l.advance()
		}
		for l.pos < len(l.src) && l.peek() != '\n' {
			rawRest.WriteRune(l.advance())
		}
		if l.peek() == '\n' {
			l.advance()
		}

		if isBlank {
			lines = append(lines, rawLine{blank: true})
		} else {
			lines = append(lines, rawLine{
				blank:  false,
				indent: indent,
				text:   expanded.String() + rawRest.String(),
			})
		}
	}

	// Trim trailing blank lines.
	for len(lines) > 0 && lines[len(lines)-1].blank {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return ""
	}

	// Find minimum indentation across non-blank lines.
	minIndent := -1
	for _, ln := range lines {
		if ln.blank {
			continue
		}
		if minIndent == -1 || ln.indent < minIndent {
			minIndent = ln.indent
		}
	}
	if minIndent < 0 {
		minIndent = 0
	}

	out := make([]string, len(lines))
	for i, ln := range lines {
		if ln.blank {
			out[i] = ""
		} else if len(ln.text) >= minIndent {
			out[i] = ln.text[minIndent:]
		} else {
			out[i] = ln.text
		}
	}
	return strings.Join(out, "\n")
}

func (l *Lexer) readIdent() token.Token {
	pos := l.curPos()
	var sb strings.Builder
	for l.pos < len(l.src) && isIdentPart(l.peek()) {
		sb.WriteRune(l.advance())
	}
	lit := sb.String()
	return token.Token{
		Type:    token.LookupIdent(lit),
		Literal: lit,
		Pos:     pos,
	}
}

func (l *Lexer) readInt() token.Token {
	pos := l.curPos()
	var sb strings.Builder
	for l.pos < len(l.src) {
		r := l.peek()
		if r < '0' || r > '9' {
			break
		}
		sb.WriteRune(l.advance())
	}
	return token.Token{
		Type:    token.INT,
		Literal: sb.String(),
		Pos:     pos,
	}
}

func (l *Lexer) readString() token.Token {
	pos := l.curPos()
	quote := l.advance() // consume opening ' or "

	// Check for triple-quoted string """...""" or '''...'''.
	if l.peek() == quote && l.peekAt(1) == quote {
		l.advance()
		l.advance()
		return l.readTripleString(pos, quote)
	}

	var sb strings.Builder
	for l.pos < len(l.src) {
		r := l.peek()
		if r == '\n' {
			return l.errorToken(pos, "unterminated string literal")
		}
		if r == quote {
			l.advance()
			return token.Token{Type: token.STRING, Literal: sb.String(), Pos: pos}
		}
		if r == '\\' {
			l.advance()
			if l.pos >= len(l.src) || l.peek() == '\n' {
				return l.errorToken(pos, "unterminated escape sequence in string literal")
			}
			esc := l.advance()
			switch esc {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			case '\\':
				sb.WriteByte('\\')
			case '"':
				sb.WriteByte('"')
			case '\'':
				sb.WriteByte('\'')
			case '$':
				// Preserve \$ so checker can distinguish escaped \${var} from ${var}.
				sb.WriteString(`\$`)
			default:
				sb.WriteByte('\\')
				sb.WriteRune(esc)
			}
			continue
		}
		sb.WriteRune(l.advance())
	}
	return l.errorToken(pos, "unterminated string literal")
}

func (l *Lexer) readTripleString(pos token.Position, quote rune) token.Token {
	// Strip a single immediate newline after opening triple quotes.
	hadLeadingNewline := false
	if l.peek() == '\n' {
		l.advance()
		hadLeadingNewline = true
	}

	var sb strings.Builder
	for l.pos < len(l.src) {
		if l.peek() == quote && l.peekAt(1) == quote && l.peekAt(2) == quote {
			l.advance()
			l.advance()
			l.advance()
			return token.Token{
				Type:    token.STRING,
				Literal: dedentTripleString(sb.String(), hadLeadingNewline),
				Pos:     pos,
			}
		}
		if l.peek() == '\\' {
			l.advance()
			if l.pos >= len(l.src) {
				return l.errorToken(pos, "unterminated triple-quoted string")
			}
			esc := l.advance()
			switch esc {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			case '\\':
				sb.WriteByte('\\')
			case '"':
				sb.WriteByte('"')
			case '\'':
				sb.WriteByte('\'')
			case '$':
				sb.WriteString(`\$`)
			default:
				sb.WriteByte('\\')
				sb.WriteRune(esc)
			}
			continue
		}
		sb.WriteRune(l.advance())
	}
	return l.errorToken(pos, "unterminated triple-quoted string")
}

func dedentTripleString(raw string, hadLeadingNewline bool) string {
	if !hadLeadingNewline && !strings.Contains(raw, "\n") {
		return raw
	}
	lines := strings.Split(raw, "\n")
	if len(lines) > 0 && strings.Trim(lines[len(lines)-1], " \t") == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return ""
	}

	startIdx := 0
	if !hadLeadingNewline {
		startIdx = 1
	}

	minIndent := -1
	expanded := make([]string, len(lines))
	isBlank := make([]bool, len(lines))
	for i := startIdx; i < len(lines); i++ {
		ln := lines[i]
		var lead strings.Builder
		indent := 0
		j := 0
		for j < len(ln) {
			if ln[j] == ' ' {
				indent++
				lead.WriteByte(' ')
				j++
			} else if ln[j] == '\t' {
				indent += 4
				lead.WriteString("    ")
				j++
			} else {
				break
			}
		}
		if j == len(ln) {
			isBlank[i] = true
			continue
		}
		expanded[i] = lead.String() + ln[j:]
		if minIndent == -1 || indent < minIndent {
			minIndent = indent
		}
	}
	if minIndent < 0 {
		minIndent = 0
	}

	for i := startIdx; i < len(lines); i++ {
		if isBlank[i] {
			lines[i] = ""
		} else if len(expanded[i]) >= minIndent {
			lines[i] = expanded[i][minIndent:]
		} else {
			lines[i] = expanded[i]
		}
	}
	return strings.Join(lines, "\n")
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentPart(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
