package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mateimmo14/AI-Lang/internal/ast"
	"github.com/mateimmo14/AI-Lang/internal/lexer"
	"github.com/mateimmo14/AI-Lang/internal/token"
)

// ParseError describes a syntax error at a specific source position.
type ParseError struct {
	Pos     token.Position
	Message string
}

func (e ParseError) Error() string {
	return fmt.Sprintf("%s: %s", e.Pos, e.Message)
}

// Parser turns a token slice into an AST Program.
type Parser struct {
	file   string
	tokens []token.Token
	pos    int
	errors []ParseError
}

// Parse lexes and parses an AI-Lang source file into an *ast.Program.
func Parse(file, src string) (*ast.Program, []ParseError) {
	toks, lexErr := lexer.Tokenize(file, src)
	if lexErr != nil {
		var errPos token.Position
		msg := lexErr.Error()
		if len(toks) > 0 && toks[len(toks)-1].Type == token.ILLEGAL {
			last := toks[len(toks)-1]
			errPos = last.Pos
			msg = last.Literal
		} else {
			errPos = token.Position{File: file, Line: 1, Column: 1}
		}
		return nil, []ParseError{{Pos: errPos, Message: msg}}
	}

	p := &Parser{
		file:   file,
		tokens: toks,
	}
	prog := p.parseProgram()
	return prog, p.errors
}

func (p *Parser) cur() token.Token {
	if p.pos >= len(p.tokens) {
		return token.Token{Type: token.EOF, Pos: token.Position{File: p.file}}
	}
	return p.tokens[p.pos]
}

func (p *Parser) peek(offset int) token.Token {
	idx := p.pos + offset
	if idx >= len(p.tokens) {
		return token.Token{Type: token.EOF, Pos: token.Position{File: p.file}}
	}
	return p.tokens[idx]
}

func (p *Parser) advance() token.Token {
	tok := p.cur()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *Parser) addError(pos token.Position, format string, args ...any) {
	p.errors = append(p.errors, ParseError{
		Pos:     pos,
		Message: fmt.Sprintf(format, args...),
	})
}

func (p *Parser) skipNewlines() {
	for p.cur().Type == token.NEWLINE {
		p.advance()
	}
}

func (p *Parser) expectEndOfLine() {
	switch p.cur().Type {
	case token.NEWLINE:
		p.advance()
	case token.EOF, token.DEDENT:
		// Implicit end of statement at block/file boundary.
	default:
		p.addError(p.cur().Pos, "expected end of line, got %s", p.cur().Type)
		p.syncToNextLine()
	}
}

func (p *Parser) syncToNextLine() {
	for p.cur().Type != token.NEWLINE && p.cur().Type != token.EOF && p.cur().Type != token.DEDENT {
		p.advance()
	}
	if p.cur().Type == token.NEWLINE {
		p.advance()
	}
}

func (p *Parser) expect(tp token.Type, context string) (token.Token, bool) {
	if p.cur().Type == tp {
		return p.advance(), true
	}
	p.addError(p.cur().Pos, "expected %s %s, got %s", tp, context, p.cur().Type)
	return token.Token{}, false
}

func (p *Parser) parseProgram() *ast.Program {
	prog := &ast.Program{File: p.file}
	p.skipNewlines()
	for p.cur().Type != token.EOF {
		if p.cur().Type == token.DEDENT {
			p.addError(p.cur().Pos, "unexpected dedent at top level")
			p.advance()
			p.skipNewlines()
			continue
		}
		stmt := p.parseStmt()
		if stmt != nil {
			prog.Stmts = append(prog.Stmts, stmt)
		}
		p.skipNewlines()
	}
	return prog
}

func (p *Parser) parseBlock() []ast.Stmt {
	p.skipNewlines()
	if p.cur().Type != token.INDENT {
		p.addError(p.cur().Pos, "expected indented block")
		return nil
	}
	p.advance() // consume INDENT
	p.skipNewlines()

	var stmts []ast.Stmt
	for p.cur().Type != token.DEDENT && p.cur().Type != token.EOF {
		stmt := p.parseStmt()
		if stmt != nil {
			stmts = append(stmts, stmt)
		}
		p.skipNewlines()
	}
	if p.cur().Type == token.DEDENT {
		p.advance()
	}
	return stmts
}

func (p *Parser) parseStmt() ast.Stmt {
	tok := p.cur()
	switch tok.Type {
	case token.NAME:
		return p.parseNameStmt()
	case token.PARAM:
		return p.parseParamStmt()
	case token.TYPE:
		return p.parseTypeStmt()
	case token.IMPORT:
		return p.parseImportStmt()
	case token.ADD:
		return p.parseAddStmt()
	case token.CONTEXT:
		return p.parseContextStmt()
	case token.EMBED:
		return p.parseEmbedStmt()
	case token.AVOID:
		return p.parseAvoidStmt()
	case token.TEMPLATE:
		return p.parseTemplateStmt()
	case token.RULE:
		return p.parseRuleStmt()
	case token.NOTE:
		return p.parseNoteStmt()
	case token.RUN:
		return p.parseRunStmt()
	case token.VERIFY:
		return p.parseVerifyStmt()
	case token.CODE:
		return p.parseCodeStmt()
	case token.FUNCTION:
		return p.parseFunctionStmt()
	case token.STEP:
		return p.parseStepStmt()
	case token.IF:
		return p.parseIfStmt()
	case token.FOR:
		return p.parseForStmt()
	case token.DO:
		return p.parseDoStmt()
	case token.IDENT:
		if p.peek(1).Type == token.ASSIGN {
			return p.parseAssignStmt()
		}
		return p.parseExprStmt()
	default:
		return p.parseExprStmt()
	}
}

func (p *Parser) parseNameStmt() ast.Stmt {
	tok := p.advance() // consume 'name'
	val := p.parseExpr()
	if val == nil {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.NameStmt{Position: tok.Pos, Value: val}
}

func (p *Parser) parseParamStmt() ast.Stmt {
	tok := p.advance() // consume 'param'
	nameTok, ok := p.expect(token.IDENT, "parameter name after 'param'")
	if !ok {
		p.syncToNextLine()
		return nil
	}
	var def ast.Expr
	if p.cur().Type == token.ASSIGN {
		p.advance() // consume '='
		def = p.parseExpr()
		if def == nil {
			p.syncToNextLine()
			return nil
		}
	}
	p.expectEndOfLine()
	return &ast.ParamStmt{Position: tok.Pos, Name: nameTok.Literal, Default: def}
}

func (p *Parser) parseTypeStmt() ast.Stmt {
	tok := p.advance() // consume 'type'
	intent := ""
	if p.cur().Type == token.IDENT && (p.cur().Literal == "new" || p.cur().Literal == "edit") && p.peek(1).Type == token.FILE {
		intent = p.advance().Literal
	}
	switch p.cur().Type {
	case token.FILE:
		p.advance()
		target := p.parseExpr()
		if target == nil {
			p.syncToNextLine()
			return nil
		}
		p.expectEndOfLine()
		return &ast.TypeStmt{Position: tok.Pos, Mode: "file", Intent: intent, Target: target}
	case token.RUN:
		p.advance()
		p.expectEndOfLine()
		return &ast.TypeStmt{Position: tok.Pos, Mode: "run"}
	default:
		p.addError(p.cur().Pos, "expected 'file <target>', 'new file <target>', 'edit file <target>', or 'run' after 'type', got %s", p.cur().Type)
		p.syncToNextLine()
		return nil
	}
}

func (p *Parser) parseImportStmt() ast.Stmt {
	tok := p.advance() // consume 'import'
	strTok, ok := p.expect(token.STRING, "path after 'import'")
	if !ok {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.ImportStmt{Position: tok.Pos, Path: strTok.Literal}
}

func (p *Parser) parseAddStmt() ast.Stmt {
	tok := p.advance() // consume 'add'
	if _, ok := p.expect(token.LPAREN, "after 'add'"); !ok {
		p.syncToNextLine()
		return nil
	}
	pathExpr := p.parseExpr()
	if pathExpr == nil {
		p.syncToNextLine()
		return nil
	}
	if _, ok := p.expect(token.RPAREN, "after add path"); !ok {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.AddStmt{Position: tok.Pos, Path: pathExpr}
}

func (p *Parser) parseContextStmt() ast.Stmt {
	tok := p.advance() // consume 'context'
	target := p.parseExpr()
	if target == nil {
		p.syncToNextLine()
		return nil
	}
	var note ast.Expr
	if p.cur().Type == token.AS {
		p.advance()
		note = p.parseExpr()
		if note == nil {
			p.syncToNextLine()
			return nil
		}
	}
	p.expectEndOfLine()
	return &ast.ContextStmt{Position: tok.Pos, Target: target, Note: note}
}

func (p *Parser) parseEmbedStmt() ast.Stmt {
	tok := p.advance() // consume 'embed'
	path := p.parseExpr()
	if path == nil {
		p.syncToNextLine()
		return nil
	}
	var note ast.Expr
	var lineStart, lineEnd int
	var lineRange ast.Expr
	seenLines := false

	for {
		if p.cur().Type == token.AS {
			if note != nil {
				p.addError(p.cur().Pos, "duplicate 'as' clause in embed statement")
				p.syncToNextLine()
				return nil
			}
			p.advance()
			note = p.parseExpr()
			if note == nil {
				p.syncToNextLine()
				return nil
			}
			continue
		}
		if p.cur().Type == token.IDENT && (p.cur().Literal == "lines" || p.cur().Literal == "line") {
			if seenLines {
				p.addError(p.cur().Pos, "duplicate 'lines' clause in embed statement")
				p.syncToNextLine()
				return nil
			}
			seenLines = true
			p.advance()
			if p.cur().Type == token.INT {
				startTok := p.advance()
				start, err := strconv.Atoi(startTok.Literal)
				if err != nil || start < 1 {
					p.addError(startTok.Pos, "embed line number must be a positive integer")
					p.syncToNextLine()
					return nil
				}
				lineStart = start
				lineEnd = start
				if p.cur().Type == token.MINUS {
					p.advance()
					endTok, ok := p.expect(token.INT, "end line number after '-'")
					if !ok {
						p.syncToNextLine()
						return nil
					}
					end, err := strconv.Atoi(endTok.Literal)
					if err != nil || end < 1 {
						p.addError(endTok.Pos, "embed end line number must be a positive integer")
						p.syncToNextLine()
						return nil
					}
					if end < start {
						p.addError(endTok.Pos, "embed line range start (%d) cannot exceed end (%d)", start, end)
						p.syncToNextLine()
						return nil
					}
					lineEnd = end
				}
			} else {
				lineRange = p.parseExpr()
				if lineRange == nil {
					p.syncToNextLine()
					return nil
				}
			}
			continue
		}
		break
	}

	p.expectEndOfLine()
	return &ast.EmbedStmt{
		Position:  tok.Pos,
		Path:      path,
		Note:      note,
		LineStart: lineStart,
		LineEnd:   lineEnd,
		LineRange: lineRange,
	}
}

func (p *Parser) parseAvoidStmt() ast.Stmt {
	tok := p.advance() // consume 'avoid'
	text := p.parseExpr()
	if text == nil {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.AvoidStmt{Position: tok.Pos, Text: text}
}

func (p *Parser) parseTemplateStmt() ast.Stmt {
	tok := p.advance() // consume 'template'
	nameTok, ok := p.expect(token.IDENT, "template name")
	if !ok {
		p.syncToNextLine()
		return nil
	}
	if _, ok := p.expect(token.LPAREN, "after template name"); !ok {
		p.syncToNextLine()
		return nil
	}
	var params []string
	seen := make(map[string]bool)
	if p.cur().Type != token.RPAREN {
		for {
			paramTok, ok := p.expect(token.IDENT, "parameter name")
			if !ok {
				p.syncToNextLine()
				return nil
			}
			if seen[paramTok.Literal] {
				p.addError(paramTok.Pos, "duplicate parameter %q in template %q", paramTok.Literal, nameTok.Literal)
			}
			seen[paramTok.Literal] = true
			params = append(params, paramTok.Literal)
			if p.cur().Type == token.COMMA {
				p.advance()
				continue
			}
			break
		}
	}
	if _, ok := p.expect(token.RPAREN, "after template parameters"); !ok {
		p.syncToNextLine()
		return nil
	}
	if _, ok := p.expect(token.COLON, "after template signature"); !ok {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	body := p.parseBlock()
	return &ast.TemplateStmt{
		Position: tok.Pos,
		Name:     nameTok.Literal,
		Params:   params,
		Body:     body,
	}
}

func (p *Parser) parseRuleStmt() ast.Stmt {
	tok := p.advance() // consume 'rule'
	text := p.parseExpr()
	if text == nil {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.RuleStmt{Position: tok.Pos, Text: text}
}

func (p *Parser) parseNoteStmt() ast.Stmt {
	tok := p.advance() // consume 'note'
	text := p.parseExpr()
	if text == nil {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.NoteStmt{Position: tok.Pos, Text: text}
}

func (p *Parser) parseRunStmt() ast.Stmt {
	tok := p.advance() // consume 'run'
	cmd := p.parseExpr()
	if cmd == nil {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.RunStmt{Position: tok.Pos, Command: cmd}
}

func (p *Parser) parseVerifyStmt() ast.Stmt {
	tok := p.advance() // consume 'verify'
	chk := p.parseExpr()
	if chk == nil {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.VerifyStmt{Position: tok.Pos, Check: chk}
}

func (p *Parser) parseCodeStmt() ast.Stmt {
	tok := p.advance() // consume 'code'

	// Case 1: `code:` followed by RAW_BLOCK.
	if p.cur().Type == token.COLON {
		p.advance()
		rawTok, ok := p.expect(token.RAW_BLOCK, "body after 'code:'")
		if !ok {
			p.syncToNextLine()
			return nil
		}
		p.expectEndOfLine()
		return &ast.CodeStmt{Position: tok.Pos, Body: rawTok.Literal}
	}

	// Case 2: Parse first expression (either language or inline body).
	first := p.parseExpr()
	if first == nil {
		p.syncToNextLine()
		return nil
	}

	// Case 2a: `code <lang>:` followed by RAW_BLOCK.
	if p.cur().Type == token.COLON {
		p.advance()
		rawTok, ok := p.expect(token.RAW_BLOCK, "body after 'code <lang>:'")
		if !ok {
			p.syncToNextLine()
			return nil
		}
		p.expectEndOfLine()
		return &ast.CodeStmt{Position: tok.Pos, Language: first, Body: rawTok.Literal}
	}

	// Case 2b: `code <lang> <string>` (inline code block with explicit language).
	if p.cur().Type == token.STRING {
		bodyTok := p.advance()
		p.expectEndOfLine()
		return &ast.CodeStmt{Position: tok.Pos, Language: first, Body: bodyTok.Literal}
	}

	// Case 2c: `code <string>` (inline code block without language).
	if strLit, ok := first.(*ast.StringLit); ok {
		p.expectEndOfLine()
		return &ast.CodeStmt{Position: tok.Pos, Body: strLit.Value}
	}

	p.addError(p.cur().Pos, "expected ':' or code string after 'code'")
	p.syncToNextLine()
	return nil
}

func (p *Parser) parseFunctionStmt() ast.Stmt {
	tok := p.advance() // consume 'function'
	first, ok := p.expect(token.IDENT, "function name")
	if !ok {
		p.syncToNextLine()
		return nil
	}
	var parts []string
	parts = append(parts, first.Literal)
	for p.cur().Type == token.DOT {
		p.advance()
		next, ok := p.expect(token.IDENT, "identifier after '.' in function name")
		if !ok {
			p.syncToNextLine()
			return nil
		}
		parts = append(parts, next.Literal)
	}
	if _, ok := p.expect(token.COLON, "after function name"); !ok {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	body := p.parseBlock()
	return &ast.FunctionStmt{
		Position: tok.Pos,
		Name:     strings.Join(parts, "."),
		Body:     body,
	}
}

func (p *Parser) parseStepStmt() ast.Stmt {
	tok := p.advance() // consume 'step'
	title := p.parseExpr()
	if title == nil {
		p.syncToNextLine()
		return nil
	}
	if _, ok := p.expect(token.COLON, "after step title"); !ok {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	body := p.parseBlock()
	return &ast.StepStmt{Position: tok.Pos, Title: title, Body: body}
}

func (p *Parser) parseIfStmt() ast.Stmt {
	tok := p.advance() // consume 'if'
	cond := p.parseExpr()
	if cond == nil {
		p.syncToNextLine()
		return nil
	}
	if _, ok := p.expect(token.COLON, "after if condition"); !ok {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	thenBody := p.parseBlock()

	var elseBody []ast.Stmt
	p.skipNewlines()
	if p.cur().Type == token.ELSE {
		p.advance()
		if _, ok := p.expect(token.COLON, "after 'else'"); !ok {
			p.syncToNextLine()
			return &ast.IfStmt{Position: tok.Pos, Condition: cond, Then: thenBody}
		}
		p.expectEndOfLine()
		elseBody = p.parseBlock()
	}

	return &ast.IfStmt{
		Position:  tok.Pos,
		Condition: cond,
		Then:      thenBody,
		Else:      elseBody,
	}
}

func (p *Parser) parseForStmt() ast.Stmt {
	tok := p.advance() // consume 'for'
	iter := p.parseExpr()
	if iter == nil {
		p.syncToNextLine()
		return nil
	}
	if _, ok := p.expect(token.COLON, "after for clause"); !ok {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	body := p.parseBlock()
	return &ast.ForStmt{Position: tok.Pos, Iterator: iter, Body: body}
}

func (p *Parser) parseAssignStmt() ast.Stmt {
	ident := p.advance() // consume IDENT
	p.advance()          // consume '='
	val := p.parseExpr()
	if val == nil {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.AssignStmt{Position: ident.Pos, Name: ident.Literal, Value: val}
}

func (p *Parser) parseExprStmt() ast.Stmt {
	pos := p.cur().Pos
	expr := p.parseExpr()
	if expr == nil {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.ExprStmt{Position: pos, Expr: expr}
}

func (p *Parser) parseDoStmt() ast.Stmt {
	tok := p.advance() // consume 'do'
	val := p.parseExpr()
	if val == nil {
		p.syncToNextLine()
		return nil
	}
	p.expectEndOfLine()
	return &ast.DoStmt{Position: tok.Pos, Value: val}
}

func (p *Parser) parseExpr() ast.Expr {
	left := p.parsePostfix()
	if left == nil {
		return nil
	}
	for p.cur().Type == token.PLUS {
		op := p.advance()
		right := p.parsePostfix()
		if right == nil {
			return nil
		}
		left = &ast.ConcatExpr{
			Position: op.Pos,
			Left:     left,
			Right:    right,
		}
	}
	return left
}

func (p *Parser) parsePostfix() ast.Expr {
	expr := p.parsePrimary()
	if expr == nil {
		return nil
	}
	for p.cur().Type == token.DOT {
		p.advance() // consume '.'
		methodTok, ok := p.expect(token.IDENT, "method name after '.'")
		if !ok {
			return nil
		}
		if _, ok := p.expect(token.LPAREN, "to start method arguments"); !ok {
			return nil
		}
		var args []ast.Expr
		if p.cur().Type != token.RPAREN {
			for {
				arg := p.parseExpr()
				if arg == nil {
					return nil
				}
				args = append(args, arg)
				if p.cur().Type == token.COMMA {
					p.advance()
					continue
				}
				break
			}
		}
		if _, ok := p.expect(token.RPAREN, "to close method arguments"); !ok {
			return nil
		}
		expr = &ast.MethodCallExpr{
			Position: methodTok.Pos,
			Receiver: expr,
			Method:   methodTok.Literal,
			Args:     args,
		}
	}
	return expr
}

func (p *Parser) parsePrimary() ast.Expr {
	tok := p.cur()
	switch tok.Type {
	case token.STRING:
		p.advance()
		return &ast.StringLit{Position: tok.Pos, Value: tok.Literal}
	case token.IDENT:
		p.advance()
		if p.cur().Type == token.LPAREN {
			p.advance() // consume '('
			var args []ast.Expr
			if p.cur().Type != token.RPAREN {
				for {
					arg := p.parseExpr()
					if arg == nil {
						return nil
					}
					args = append(args, arg)
					if p.cur().Type == token.COMMA {
						p.advance()
						continue
					}
					break
				}
			}
			if _, ok := p.expect(token.RPAREN, "to close call arguments"); !ok {
				return nil
			}
			return &ast.CallExpr{Position: tok.Pos, Name: tok.Literal, Args: args}
		}
		return &ast.IdentExpr{Position: tok.Pos, Name: tok.Literal}
	case token.PROMPT:
		p.advance()
		if _, ok := p.expect(token.LPAREN, "after 'prompt'"); !ok {
			return nil
		}
		text := p.parseExpr()
		if text == nil {
			return nil
		}
		if _, ok := p.expect(token.RPAREN, "after prompt text"); !ok {
			return nil
		}
		return &ast.PromptExpr{Position: tok.Pos, Text: text}
	case token.CODE:
		return p.parseCodeExpr()
	case token.LPAREN:
		p.advance()
		inner := p.parseExpr()
		if inner == nil {
			return nil
		}
		if _, ok := p.expect(token.RPAREN, "to close grouped expression"); !ok {
			return nil
		}
		return inner
	default:
		p.addError(tok.Pos, "unexpected token %s in expression", tok.Type)
		return nil
	}
}

func (p *Parser) parseCodeExpr() ast.Expr {
	tok := p.advance() // consume 'code'

	if p.cur().Type == token.COLON {
		p.advance()
		rawTok, ok := p.expect(token.RAW_BLOCK, "body after 'code:'")
		if !ok {
			return nil
		}
		return &ast.CodeExpr{Position: tok.Pos, Body: rawTok.Literal}
	}

	first := p.parseExpr()
	if first == nil {
		return nil
	}

	if p.cur().Type == token.COLON {
		p.advance()
		rawTok, ok := p.expect(token.RAW_BLOCK, "body after 'code <lang>:'")
		if !ok {
			return nil
		}
		return &ast.CodeExpr{Position: tok.Pos, Language: first, Body: rawTok.Literal}
	}

	if p.cur().Type == token.STRING {
		bodyTok := p.advance()
		return &ast.CodeExpr{Position: tok.Pos, Language: first, Body: bodyTok.Literal}
	}

	if strLit, ok := first.(*ast.StringLit); ok {
		return &ast.CodeExpr{Position: tok.Pos, Body: strLit.Value}
	}

	p.addError(p.cur().Pos, "expected ':' or code string after 'code'")
	return nil
}
