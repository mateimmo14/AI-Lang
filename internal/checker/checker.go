package checker

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/mateimmo14/AI-Lang/internal/ast"
	"github.com/mateimmo14/AI-Lang/internal/parser"
	"github.com/mateimmo14/AI-Lang/internal/token"
)

// Diagnostic represents an error or warning produced during semantic checking.
type Diagnostic struct {
	Pos      token.Position
	Severity string // "error" or "warning"
	Message  string
}

func (d Diagnostic) String() string {
	return fmt.Sprintf("%s: %s: %s", d.Pos, d.Severity, d.Message)
}

// FileLoader reads the contents of an .al or embedded file given its resolved path.
type FileLoader func(path string) (string, error)

// GlobFunc expands a file glob pattern into matching paths.
type GlobFunc func(pattern string) ([]string, error)

// StatFunc inspects file metadata on disk for path verification.
type StatFunc func(path string) (os.FileInfo, error)

// CheckOptions configures optional loader, glob, stat, parameter overrides, and path verification.
type CheckOptions struct {
	Loader      FileLoader
	Glob        GlobFunc
	Stat        StatFunc
	Vars        map[string]string
	VerifyPaths bool
}

// OSFileLoader reads files from the local filesystem.
func OSFileLoader(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ContextItem represents a file, symbol, or resource to inspect.
type ContextItem struct {
	Target string
	Note   string
}

// EmbedItem represents a local file whose contents are embedded inline at compile time.
type EmbedItem struct {
	Path      string
	Note      string
	Language  string
	Content   string
	StartLine int // optional 1-based start line (0 when full file)
	EndLine   int // optional 1-based inclusive end line (0 when full file)
}

// ResolvedProgram is the checked intermediate representation ready for Markdown compilation.
type ResolvedProgram struct {
	SourceFile   string
	OutputName   string
	Mode         string // "file" or "run"
	FileIntent   string // "", "new", or "edit"
	TargetFile   string
	Dependencies []string
	Contexts     []ContextItem
	Embeds       []EmbedItem
	Rules        []string
	Avoids       []string
	Items        []PlanItem
}

// PlanItem is a node in the ordered top-to-bottom execution plan.
type PlanItem interface {
	planItem()
}

// SectionItem groups items under a `function` or `step` heading.
type SectionItem struct {
	Kind  string // "function" or "step"
	Name  string
	Items []PlanItem
}

func (*SectionItem) planItem() {}

// PromptStep represents an executed prompt instruction.
type PromptStep struct {
	Instruction  string
	Further      string
	Contexts     []string
	Expectations []string
}

func (*PromptStep) planItem() {}

// CodeStep represents a verbatim code snippet or block.
type CodeStep struct {
	Language     string
	Body         string
	Further      string
	Contexts     []string
	Expectations []string
}

func (*CodeStep) planItem() {}

// ContextStep represents an inline `context` directive inside a block.
type ContextStep struct {
	Target string
	Note   string
}

func (*ContextStep) planItem() {}

// RuleStep represents an inline `rule` directive inside a block.
type RuleStep struct {
	Text string
}

func (*RuleStep) planItem() {}

// AvoidStep represents an inline `avoid` negative constraint inside a block.
type AvoidStep struct {
	Text string
}

func (*AvoidStep) planItem() {}

// EmbedStep represents an inline `embed` file block inside a step or function.
type EmbedStep struct {
	Path      string
	Note      string
	Language  string
	Content   string
	StartLine int // optional 1-based start line (0 when full file)
	EndLine   int // optional 1-based inclusive end line (0 when full file)
}

func (*EmbedStep) planItem() {}

// NoteStep represents an inline `note` directive.
type NoteStep struct {
	Text string
}

func (*NoteStep) planItem() {}

// RunStep represents a shell command checkpoint (`run "..."`).
type RunStep struct {
	Command string
}

func (*RunStep) planItem() {}

// VerifyStep represents a verification assertion (`verify "..."`).
type VerifyStep struct {
	Check string
}

func (*VerifyStep) planItem() {}

// IfStep represents a conditional branch (`if ...: ... else: ...`).
type IfStep struct {
	Condition string
	Then      []PlanItem
	Else      []PlanItem
}

func (*IfStep) planItem() {}

// ForStep represents an iterative instruction (`for ...: ...`).
type ForStep struct {
	Iterator string
	Body     []PlanItem
}

func (*ForStep) planItem() {}

// AddedFileItem embeds a file-typed .al compilation inside a `type run` program.
type AddedFileItem struct {
	SourceFile string
	TargetFile string
	FileIntent string
	Contexts   []ContextItem
	Embeds     []EmbedItem
	Rules      []string
	Avoids     []string
	Items      []PlanItem
}

func (*AddedFileItem) planItem() {}

// internal placeholder removed or materialized after checking
type deferredPromptSlot struct {
	decl *promptDecl
	val  promptVal
}

func (*deferredPromptSlot) planItem() {}

type deferredCodeSlot struct {
	decl *promptDecl
	val  codeVal
}

func (*deferredCodeSlot) planItem() {}

type promptDecl struct {
	Name      string
	Pos       token.Position
	Proceeded bool
}

type value interface {
	isValue()
}

type stringVal struct {
	val string
}

func (stringVal) isValue() {}

type promptVal struct {
	instruction  string
	contexts     []string
	expectations []string
	decl         *promptDecl
}

func (promptVal) isValue() {}

type codeVal struct {
	language     string
	body         string
	contexts     []string
	expectations []string
	decl         *promptDecl
}

func (codeVal) isValue() {}

type executedVal struct {
	step PlanItem
}

func (executedVal) isValue() {}

type scope struct {
	parent *scope
	vars   map[string]value
}

func newScope(parent *scope) *scope {
	return &scope{parent: parent, vars: make(map[string]value)}
}

func (s *scope) lookup(name string) (value, bool) {
	for cur := s; cur != nil; cur = cur.parent {
		if v, ok := cur.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

func (s *scope) set(name string, v value) {
	s.vars[name] = v
}

// CheckFile reads, parses, and checks an .al file from disk.
func CheckFile(entryPath string) (*ResolvedProgram, []Diagnostic) {
	return CheckFileWithOptions(entryPath, CheckOptions{})
}

// CheckFileWithOptions reads, parses, and checks an .al file from disk with CheckOptions.
func CheckFileWithOptions(entryPath string, opts CheckOptions) (*ResolvedProgram, []Diagnostic) {
	clean := filepath.Clean(entryPath)
	loader := opts.Loader
	if loader == nil {
		loader = OSFileLoader
	}
	src, err := loader(clean)
	if err != nil {
		return nil, []Diagnostic{{
			Pos:      token.Position{File: clean, Line: 1, Column: 1},
			Severity: "error",
			Message:  fmt.Sprintf("cannot read file: %v", err),
		}}
	}
	opts.Loader = loader
	return CheckSourceWithOptions(clean, src, opts)
}

// CheckSource parses and checks an .al program starting from filePath and src,
// resolving imports and `add()` targets using loader.
func CheckSource(filePath, src string, loader FileLoader) (*ResolvedProgram, []Diagnostic) {
	return CheckSourceWithGlob(filePath, src, loader, filepath.Glob)
}

// CheckSourceWithGlob parses and checks an .al program using custom file and glob resolvers.
func CheckSourceWithGlob(filePath, src string, loader FileLoader, globFn GlobFunc) (*ResolvedProgram, []Diagnostic) {
	return CheckSourceWithOptions(filePath, src, CheckOptions{
		Loader: loader,
		Glob:   globFn,
	})
}

// CheckSourceWithOptions parses and checks an .al program with full CheckOptions.
func CheckSourceWithOptions(filePath, src string, opts CheckOptions) (*ResolvedProgram, []Diagnostic) {
	loader := opts.Loader
	if loader == nil {
		loader = OSFileLoader
	}
	globFn := opts.Glob
	if globFn == nil {
		globFn = filepath.Glob
	}
	statFn := opts.Stat
	if statFn == nil {
		statFn = os.Stat
	}
	varsCopy := make(map[string]string, len(opts.Vars))
	for k, v := range opts.Vars {
		varsCopy[k] = v
	}
	c := &checker{
		loader:         loader,
		glob:           globFn,
		stat:           statFn,
		vars:           varsCopy,
		verifyPaths:    opts.VerifyPaths,
		activeStack:    []string{filepath.Clean(filePath)},
		imported:       make(map[string]bool),
		templates:      make(map[string]*templateDef),
		declaredParams: make(map[string]bool),
		knownParams:    make(map[string]bool),
		depSet:         make(map[string]bool),
		rootScope:      newScope(nil),
	}
	prog := c.checkEntry(filepath.Clean(filePath), src, false)
	return prog, c.diags
}

type templateDef struct {
	Name   string
	Params []string
	Body   []ast.Stmt
	Pos    token.Position
	File   string
}

type checker struct {
	loader         FileLoader
	glob           GlobFunc
	stat           StatFunc
	vars           map[string]string
	verifyPaths    bool
	activeStack    []string
	imported       map[string]bool
	templates      map[string]*templateDef
	templateStack  []string
	declaredParams map[string]bool
	knownParams    map[string]bool
	depSet         map[string]bool
	deps           []string
	rootScope      *scope
	diags          []Diagnostic
	inFunction     bool
}

func (c *checker) recordDep(path string) {
	clean := filepath.Clean(path)
	if clean == "" || c.depSet[clean] {
		return
	}
	c.depSet[clean] = true
	c.deps = append(c.deps, clean)
}

func (c *checker) errorAt(pos token.Position, format string, args ...any) {
	c.diags = append(c.diags, Diagnostic{
		Pos:      pos,
		Severity: "error",
		Message:  fmt.Sprintf(format, args...),
	})
}

func (c *checker) warnAt(pos token.Position, format string, args ...any) {
	c.diags = append(c.diags, Diagnostic{
		Pos:      pos,
		Severity: "warning",
		Message:  fmt.Sprintf(format, args...),
	})
}

func (c *checker) checkEntry(filePath, src string, isChild bool) *ResolvedProgram {
	c.recordDep(filePath)
	astProg, parseErrs := parser.Parse(filePath, src)
	for _, pe := range parseErrs {
		c.errorAt(pe.Pos, "%s", pe.Message)
	}
	if astProg == nil {
		return &ResolvedProgram{
			SourceFile:   filePath,
			OutputName:   "PROMPT",
			Dependencies: append([]string(nil), c.deps...),
		}
	}

	resolved := &ResolvedProgram{
		SourceFile: filePath,
		OutputName: "PROMPT",
	}

	// Pre-scan top-level `type`, `name`, and `param` directives so Mode and parameters
	// are known before evaluating `type file "...${param}..."` or blocks.
	var seenType, seenName bool
	for _, stmt := range astProg.Stmts {
		switch s := stmt.(type) {
		case *ast.TypeStmt:
			if seenType {
				c.errorAt(s.Position, "duplicate 'type' directive")
				continue
			}
			seenType = true
			resolved.Mode = s.Mode
			resolved.FileIntent = s.Intent
		case *ast.NameStmt:
			if seenName {
				c.errorAt(s.Position, "duplicate 'name' directive")
				continue
			}
			seenName = true
		case *ast.ParamStmt:
			c.handleParam(s, c.rootScope)
		}
	}

	if !seenType {
		c.errorAt(token.Position{File: filePath, Line: 1, Column: 1}, "missing required 'type' directive (expected 'type file \"<target>\"' or 'type run')")
	}

	resolved.Items = c.checkStmtList(astProg.Stmts, c.rootScope, resolved, filePath, false, false)
	resolved.Items = c.finalizeDeferredPrompts(resolved.Items)

	if !isChild && len(c.vars) > 0 {
		keys := make([]string, 0, len(c.vars))
		for k := range c.vars {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		pos := token.Position{File: filePath, Line: 1, Column: 1}
		for _, k := range keys {
			if !c.knownParams[k] {
				c.errorAt(pos, "unknown --var %q: no matching 'param %s' declared", k, k)
			}
		}
	}
	resolved.Dependencies = append([]string(nil), c.deps...)
	return resolved
}

func (c *checker) checkStmtList(stmts []ast.Stmt, sc *scope, resolved *ResolvedProgram, curFile string, inBlock bool, isImport bool) []PlanItem {
	var items []PlanItem

	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.NameStmt:
			if inBlock {
				c.errorAt(s.Position, "'name' directive is only allowed at the top level")
			} else if isImport {
				c.warnAt(s.Position, "ignoring 'name' directive inside imported file")
			} else {
				nameVal, ok := c.evalString(s.Value, sc)
				if ok {
					if strings.TrimSpace(nameVal) == "" {
						c.errorAt(s.Position, "'name' requires a non-empty output name")
					} else {
						resolved.OutputName = nameVal
					}
				}
			}

		case *ast.ParamStmt:
			if inBlock {
				c.errorAt(s.Position, "'param' directive is only allowed at the top level")
			} else if isImport {
				c.handleParam(s, sc)
			}
			// Top-level ParamStmt in the non-imported file was already bound during checkEntry pre-scan.

		case *ast.TypeStmt:
			if inBlock {
				c.errorAt(s.Position, "'type' directive is only allowed at the top level")
			} else if isImport {
				c.warnAt(s.Position, "ignoring 'type' directive inside imported file")
			} else if s.Mode == "file" && resolved.TargetFile == "" {
				target, ok := c.evalString(s.Target, sc)
				if ok {
					if strings.TrimSpace(target) == "" {
						c.errorAt(s.Position, "'type file' requires a non-empty target path")
					} else {
						resolved.TargetFile = target
						if c.verifyPaths {
							if s.Intent == "edit" && !c.pathExists(target, curFile) {
								c.errorAt(s.Position, "--verify-paths: edit target %q does not exist", target)
							} else if s.Intent == "new" && c.pathExists(target, curFile) {
								c.warnAt(s.Position, "--verify-paths: new target %q already exists", target)
							}
						}
					}
				}
			}

		case *ast.ImportStmt:
			if inBlock {
				c.errorAt(s.Position, "'import' is only allowed at the top level")
				continue
			}
			c.handleImport(s, sc, resolved, curFile)

		case *ast.AddStmt:
			if resolved.Mode != "run" {
				c.errorAt(s.Position, "add() is only allowed when type is \"run\"")
				continue
			}
			if isImport {
				c.errorAt(s.Position, "add() cannot be called from an imported module")
				continue
			}
			added := c.handleAdd(s, sc, curFile)
			for _, item := range added {
				items = append(items, item)
			}

		case *ast.ContextStmt:
			target, ok := c.evalString(s.Target, sc)
			if !ok {
				continue
			}
			var note string
			if s.Note != nil {
				note, ok = c.evalString(s.Note, sc)
				if !ok {
					continue
				}
			}
			if c.verifyPaths && !c.pathExists(target, curFile) {
				c.errorAt(s.Position, "--verify-paths: context path %q does not exist", target)
			}
			if !inBlock {
				resolved.Contexts = append(resolved.Contexts, ContextItem{Target: target, Note: note})
			} else if !isImport {
				items = append(items, &ContextStep{Target: target, Note: note})
			}

		case *ast.EmbedStmt:
			em, ok := c.handleEmbed(s, sc, curFile)
			if !ok {
				continue
			}
			if !inBlock {
				resolved.Embeds = append(resolved.Embeds, em)
			} else if !isImport {
				items = append(items, &EmbedStep{
					Path:      em.Path,
					Note:      em.Note,
					Language:  em.Language,
					Content:   em.Content,
					StartLine: em.StartLine,
					EndLine:   em.EndLine,
				})
			}

		case *ast.RuleStmt:
			text, ok := c.evalString(s.Text, sc)
			if !ok {
				continue
			}
			if !inBlock {
				resolved.Rules = append(resolved.Rules, text)
			} else if !isImport {
				items = append(items, &RuleStep{Text: text})
			}

		case *ast.AvoidStmt:
			text, ok := c.evalString(s.Text, sc)
			if !ok {
				continue
			}
			if !inBlock {
				resolved.Avoids = append(resolved.Avoids, text)
			} else if !isImport {
				items = append(items, &AvoidStep{Text: text})
			}

		case *ast.TemplateStmt:
			if inBlock {
				c.errorAt(s.Position, "'template' definitions are only allowed at the top level")
				continue
			}
			if c.templates[s.Name] != nil {
				c.errorAt(s.Position, "duplicate template %q", s.Name)
				continue
			}
			c.templates[s.Name] = &templateDef{
				Name:   s.Name,
				Params: append([]string(nil), s.Params...),
				Body:   s.Body,
				Pos:    s.Position,
				File:   curFile,
			}

		case *ast.NoteStmt:
			text, ok := c.evalString(s.Text, sc)
			if !ok {
				continue
			}
			if !isImport {
				items = append(items, &NoteStep{Text: text})
			}

		case *ast.RunStmt:
			cmd, ok := c.evalString(s.Command, sc)
			if !ok {
				continue
			}
			if !isImport {
				items = append(items, &RunStep{Command: cmd})
			}

		case *ast.VerifyStmt:
			chk, ok := c.evalString(s.Check, sc)
			if !ok {
				continue
			}
			if !isImport {
				items = append(items, &VerifyStep{Check: chk})
			}

		case *ast.CodeStmt:
			var lang string
			if s.Language != nil {
				var ok bool
				lang, ok = c.evalString(s.Language, sc)
				if !ok {
					continue
				}
			}
			if strings.TrimSpace(s.Body) == "" {
				c.errorAt(s.Position, "code block body cannot be empty")
				continue
			}
			if !isImport {
				items = append(items, &CodeStep{Language: lang, Body: s.Body})
			}

		case *ast.FunctionStmt:
			if resolved.Mode == "run" {
				c.errorAt(s.Position, "functions are not allowed when type is \"run\"; use 'step \"<title>\":' to group steps instead")
				continue
			}
			if c.inFunction {
				c.errorAt(s.Position, "nested 'function' blocks are not allowed")
				continue
			}
			c.inFunction = true
			fnScope := newScope(sc)
			body := c.checkStmtList(s.Body, fnScope, resolved, curFile, true, isImport)
			c.inFunction = false
			if !isImport {
				items = append(items, &SectionItem{Kind: "function", Name: s.Name, Items: body})
			}

		case *ast.StepStmt:
			title, ok := c.evalString(s.Title, sc)
			if !ok {
				continue
			}
			stepScope := newScope(sc)
			body := c.checkStmtList(s.Body, stepScope, resolved, curFile, true, isImport)
			if !isImport {
				items = append(items, &SectionItem{Kind: "step", Name: title, Items: body})
			}

		case *ast.IfStmt:
			cond, ok := c.evalString(s.Condition, sc)
			if !ok {
				continue
			}
			thenScope := newScope(sc)
			thenItems := c.checkStmtList(s.Then, thenScope, resolved, curFile, true, isImport)
			var elseItems []PlanItem
			if len(s.Else) > 0 {
				elseScope := newScope(sc)
				elseItems = c.checkStmtList(s.Else, elseScope, resolved, curFile, true, isImport)
			}
			if !isImport {
				items = append(items, &IfStep{Condition: cond, Then: thenItems, Else: elseItems})
			}

		case *ast.ForStmt:
			iter, ok := c.evalString(s.Iterator, sc)
			if !ok {
				continue
			}
			forScope := newScope(sc)
			body := c.checkStmtList(s.Body, forScope, resolved, curFile, true, isImport)
			if !isImport {
				items = append(items, &ForStep{Iterator: iter, Body: body})
			}

		case *ast.AssignStmt:
			val, ok := c.evalExpr(s.Value, sc)
			if !ok {
				continue
			}
			switch v := val.(type) {
			case executedVal:
				c.errorAt(s.Position, ".proceed() executes a prompt or code snippet and cannot be assigned to %q", s.Name)
			case promptVal:
				if !isImport {
					decl := &promptDecl{Name: s.Name, Pos: s.Position}
					v.decl = decl
					sc.set(s.Name, v)
					items = append(items, &deferredPromptSlot{decl: decl, val: v})
				} else {
					v.decl = nil
					sc.set(s.Name, v)
				}
			case codeVal:
				if !isImport {
					decl := &promptDecl{Name: s.Name, Pos: s.Position}
					v.decl = decl
					sc.set(s.Name, v)
					items = append(items, &deferredCodeSlot{decl: decl, val: v})
				} else {
					v.decl = nil
					sc.set(s.Name, v)
				}
			default:
				sc.set(s.Name, v)
			}

		case *ast.ExprStmt:
			if call, ok := s.Expr.(*ast.CallExpr); ok {
				if !isImport {
					expanded := c.expandTemplate(call, sc, resolved)
					items = append(items, expanded...)
				}
				continue
			}
			val, ok := c.evalExpr(s.Expr, sc)
			if !ok {
				continue
			}
			if isImport {
				continue
			}
			switch v := val.(type) {
			case executedVal:
				items = append(items, v.step)
			case promptVal:
				if v.decl != nil {
					v.decl.Proceeded = true
				}
				items = append(items, &PromptStep{
					Instruction:  v.instruction,
					Contexts:     append([]string(nil), v.contexts...),
					Expectations: append([]string(nil), v.expectations...),
				})
			case codeVal:
				if v.decl != nil {
					v.decl.Proceeded = true
				}
				items = append(items, &CodeStep{
					Language:     v.language,
					Body:         v.body,
					Contexts:     append([]string(nil), v.contexts...),
					Expectations: append([]string(nil), v.expectations...),
				})
			case stringVal:
				c.warnAt(s.Position, "standalone string expression has no effect; use note, rule, or prompt()")
			}

		case *ast.DoStmt:
			val, ok := c.evalExpr(s.Value, sc)
			if !ok {
				continue
			}
			if isImport {
				continue
			}
			switch v := val.(type) {
			case stringVal:
				if strings.TrimSpace(v.val) == "" {
					c.errorAt(s.Position, "do instruction cannot be empty")
					continue
				}
				items = append(items, &PromptStep{Instruction: v.val})
			case promptVal:
				if v.decl != nil {
					v.decl.Proceeded = true
				}
				items = append(items, &PromptStep{
					Instruction:  v.instruction,
					Contexts:     append([]string(nil), v.contexts...),
					Expectations: append([]string(nil), v.expectations...),
				})
			case codeVal:
				if v.decl != nil {
					v.decl.Proceeded = true
				}
				items = append(items, &CodeStep{
					Language:     v.language,
					Body:         v.body,
					Contexts:     append([]string(nil), v.contexts...),
					Expectations: append([]string(nil), v.expectations...),
				})
			case executedVal:
				c.errorAt(s.Position, ".proceed() already executes this prompt; remove redundant 'do'")
			default:
				c.errorAt(s.Position, "expected a string, prompt, or code snippet after 'do'")
			}
		}
	}

	return items
}

func (c *checker) handleImport(stmt *ast.ImportStmt, sc *scope, resolved *ResolvedProgram, curFile string) {
	if strings.TrimSpace(stmt.Path) == "" {
		c.errorAt(stmt.Position, "import path cannot be empty")
		return
	}
	var targetPath string
	if filepath.IsAbs(stmt.Path) {
		targetPath = filepath.Clean(stmt.Path)
	} else {
		targetPath = filepath.Clean(filepath.Join(filepath.Dir(curFile), stmt.Path))
	}

	if c.inActiveStack(targetPath) {
		cycle := append(append([]string(nil), c.activeStack...), targetPath)
		c.errorAt(stmt.Position, "circular import detected: %s", strings.Join(cycle, " -> "))
		return
	}
	if c.imported[targetPath] {
		return
	}

	src, err := c.loader(targetPath)
	if err != nil {
		c.errorAt(stmt.Position, "cannot import %q: %v", stmt.Path, err)
		return
	}

	astProg, parseErrs := parser.Parse(targetPath, src)
	for _, pe := range parseErrs {
		c.errorAt(pe.Pos, "%s", pe.Message)
	}
	if astProg == nil {
		return
	}

	c.imported[targetPath] = true
	c.recordDep(targetPath)
	c.activeStack = append(c.activeStack, targetPath)
	defer func() {
		c.activeStack = c.activeStack[:len(c.activeStack)-1]
	}()

	c.checkStmtList(astProg.Stmts, sc, resolved, targetPath, false, true)
}

func (c *checker) handleEmbed(stmt *ast.EmbedStmt, sc *scope, curFile string) (EmbedItem, bool) {
	rawPath, ok := c.evalString(stmt.Path, sc)
	if !ok {
		return EmbedItem{}, false
	}
	if strings.TrimSpace(rawPath) == "" {
		c.errorAt(stmt.Position, "embed requires a non-empty file path")
		return EmbedItem{}, false
	}
	var note string
	if stmt.Note != nil {
		note, ok = c.evalString(stmt.Note, sc)
		if !ok {
			return EmbedItem{}, false
		}
	}

	filePath, inlineStart, inlineEnd, hasInlineRange, err := splitPathLineRange(rawPath)
	if err != nil {
		c.errorAt(stmt.Position, "invalid line range in embed path %q: %v", rawPath, err)
		return EmbedItem{}, false
	}
	if strings.TrimSpace(filePath) == "" {
		c.errorAt(stmt.Position, "embed requires a non-empty file path")
		return EmbedItem{}, false
	}

	var explicitStart, explicitEnd int
	hasExplicitRange := false
	if stmt.LineStart > 0 {
		hasExplicitRange = true
		explicitStart = stmt.LineStart
		explicitEnd = stmt.LineEnd
		if explicitEnd == 0 {
			explicitEnd = explicitStart
		}
	} else if stmt.LineRange != nil {
		rangeSpec, ok := c.evalString(stmt.LineRange, sc)
		if !ok {
			return EmbedItem{}, false
		}
		explicitStart, explicitEnd, err = parseLineRangeString(rangeSpec)
		if err != nil {
			c.errorAt(stmt.Position, "invalid line range %q in embed: %v", rangeSpec, err)
			return EmbedItem{}, false
		}
		hasExplicitRange = true
	}

	if hasInlineRange && hasExplicitRange {
		c.errorAt(stmt.Position, "cannot specify line range in both path and 'lines' clause")
		return EmbedItem{}, false
	}

	startLine, endLine := 0, 0
	if hasInlineRange {
		startLine, endLine = inlineStart, inlineEnd
	} else if hasExplicitRange {
		startLine, endLine = explicitStart, explicitEnd
	}

	var targetPath string
	if filepath.IsAbs(filePath) {
		targetPath = filepath.Clean(filePath)
	} else {
		targetPath = filepath.Clean(filepath.Join(filepath.Dir(curFile), filePath))
	}

	content, err := c.loader(targetPath)
	if err != nil {
		c.errorAt(stmt.Position, "cannot embed %q: %v", filePath, err)
		return EmbedItem{}, false
	}
	c.recordDep(targetPath)

	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	var finalContent string
	if startLine > 0 {
		finalContent, err = sliceLines(normalized, startLine, endLine)
		if err != nil {
			c.errorAt(stmt.Position, "cannot embed %q: %v", filePath, err)
			return EmbedItem{}, false
		}
	} else {
		finalContent = strings.TrimRight(normalized, "\n")
	}

	return EmbedItem{
		Path:      filePath,
		Note:      note,
		Language:  inferLang(filePath),
		Content:   finalContent,
		StartLine: startLine,
		EndLine:   endLine,
	}, true
}

func splitPathLineRange(rawPath string) (filePath string, start, end int, hasRange bool, err error) {
	lastColon := strings.LastIndexByte(rawPath, ':')
	if lastColon <= 0 || lastColon == len(rawPath)-1 {
		return rawPath, 0, 0, false, nil
	}
	suffix := rawPath[lastColon+1:]
	if strings.ContainsAny(suffix, `/\`) {
		return rawPath, 0, 0, false, nil
	}
	dashCount := 0
	for i := 0; i < len(suffix); i++ {
		ch := suffix[i]
		if ch >= '0' && ch <= '9' {
			continue
		}
		if ch == '-' && dashCount == 0 {
			dashCount++
			continue
		}
		return rawPath, 0, 0, false, nil
	}
	start, end, err = parseLineRangeString(suffix)
	if err != nil {
		return rawPath[:lastColon], 0, 0, true, err
	}
	return rawPath[:lastColon], start, end, true, nil
}

func parseLineRangeString(spec string) (int, int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return 0, 0, fmt.Errorf("empty line range")
	}
	parts := strings.Split(spec, "-")
	if len(parts) > 2 {
		return 0, 0, fmt.Errorf("expected <line> or <start>-<end>, got %q", spec)
	}
	start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || start < 1 {
		return 0, 0, fmt.Errorf("line numbers must be positive integers, got %q", spec)
	}
	if len(parts) == 1 {
		return start, start, nil
	}
	end, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || end < 1 {
		return 0, 0, fmt.Errorf("line numbers must be positive integers, got %q", spec)
	}
	if end < start {
		return 0, 0, fmt.Errorf("start line (%d) cannot exceed end line (%d)", start, end)
	}
	return start, end, nil
}

func sliceLines(normalized string, start, end int) (string, error) {
	trimmed := strings.TrimSuffix(normalized, "\n")
	if trimmed == "" {
		if start == end {
			return "", fmt.Errorf("line %d out of bounds (file has 0 lines)", start)
		}
		return "", fmt.Errorf("line range %d-%d out of bounds (file has 0 lines)", start, end)
	}
	lines := strings.Split(trimmed, "\n")
	if start < 1 || end < start || start > len(lines) || end > len(lines) {
		if start == end {
			return "", fmt.Errorf("line %d out of bounds (file has %d line(s))", start, len(lines))
		}
		return "", fmt.Errorf("line range %d-%d out of bounds (file has %d line(s))", start, end, len(lines))
	}
	return strings.Join(lines[start-1:end], "\n"), nil
}

func inferLang(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		return "go"
	case ".py":
		return "python"
	case ".js":
		return "javascript"
	case ".ts":
		return "typescript"
	case ".tsx":
		return "tsx"
	case ".jsx":
		return "jsx"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".toml":
		return "toml"
	case ".sql":
		return "sql"
	case ".sh", ".bash":
		return "sh"
	case ".md":
		return "markdown"
	case ".rs":
		return "rust"
	case ".html":
		return "html"
	case ".css":
		return "css"
	case ".al":
		return "al"
	default:
		return ""
	}
}

func (c *checker) expandTemplate(call *ast.CallExpr, sc *scope, resolved *ResolvedProgram) []PlanItem {
	tmpl := c.templates[call.Name]
	if tmpl == nil {
		c.errorAt(call.Position, "undefined template %q", call.Name)
		return nil
	}
	if len(call.Args) != len(tmpl.Params) {
		c.errorAt(call.Position, "template %q expects %d argument(s), got %d", call.Name, len(tmpl.Params), len(call.Args))
		return nil
	}
	for _, active := range c.templateStack {
		if active == call.Name {
			cycle := append(append([]string(nil), c.templateStack...), call.Name)
			c.errorAt(call.Position, "recursive template expansion detected: %s", strings.Join(cycle, " -> "))
			return nil
		}
	}

	argVals := make([]value, len(call.Args))
	for i, argExpr := range call.Args {
		val, ok := c.evalExpr(argExpr, sc)
		if !ok {
			return nil
		}
		if _, isExec := val.(executedVal); isExec {
			c.errorAt(argExpr.Pos(), "cannot pass .proceed() result as an argument to template %q", call.Name)
			return nil
		}
		argVals[i] = val
	}

	tmplScope := newScope(c.rootScope)
	for i, param := range tmpl.Params {
		tmplScope.set(param, argVals[i])
	}

	c.templateStack = append(c.templateStack, call.Name)
	defer func() {
		c.templateStack = c.templateStack[:len(c.templateStack)-1]
	}()

	return c.checkStmtList(tmpl.Body, tmplScope, resolved, tmpl.File, true, false)
}

func (c *checker) handleAdd(stmt *ast.AddStmt, sc *scope, curFile string) []*AddedFileItem {
	rawPath, ok := c.evalString(stmt.Path, sc)
	if !ok {
		return nil
	}
	if strings.TrimSpace(rawPath) == "" {
		c.errorAt(stmt.Position, "add() requires a non-empty file path")
		return nil
	}

	var resolvedPattern string
	if filepath.IsAbs(rawPath) {
		resolvedPattern = filepath.Clean(rawPath)
	} else {
		resolvedPattern = filepath.Clean(filepath.Join(filepath.Dir(curFile), rawPath))
	}

	if strings.ContainsAny(rawPath, "*?[") {
		matches, err := c.glob(resolvedPattern)
		if err != nil {
			c.errorAt(stmt.Position, "add(%q): invalid glob pattern: %v", rawPath, err)
			return nil
		}
		if len(matches) == 0 {
			c.errorAt(stmt.Position, "add(%q) matched no files", rawPath)
			return nil
		}
		sort.Strings(matches)
		var out []*AddedFileItem
		for _, m := range matches {
			if added := c.addSingleFile(stmt.Position, m, filepath.Clean(m)); added != nil {
				out = append(out, added)
			}
		}
		return out
	}

	if added := c.addSingleFile(stmt.Position, rawPath, resolvedPattern); added != nil {
		return []*AddedFileItem{added}
	}
	return nil
}

func (c *checker) addSingleFile(pos token.Position, displayPath, targetPath string) *AddedFileItem {
	if c.inActiveStack(targetPath) {
		cycle := append(append([]string(nil), c.activeStack...), targetPath)
		c.errorAt(pos, "circular add() reference detected: %s", strings.Join(cycle, " -> "))
		return nil
	}

	src, err := c.loader(targetPath)
	if err != nil {
		c.errorAt(pos, "cannot add %q: %v", displayPath, err)
		return nil
	}

	child := &checker{
		loader:         c.loader,
		glob:           c.glob,
		stat:           c.stat,
		vars:           c.vars,
		verifyPaths:    c.verifyPaths,
		activeStack:    append(append([]string(nil), c.activeStack...), targetPath),
		imported:       make(map[string]bool),
		templates:      make(map[string]*templateDef),
		declaredParams: make(map[string]bool),
		knownParams:    make(map[string]bool),
		depSet:         make(map[string]bool),
		rootScope:      newScope(nil),
	}
	childProg := child.checkEntry(targetPath, src, true)
	c.diags = append(c.diags, child.diags...)
	for k := range child.knownParams {
		c.knownParams[k] = true
	}
	for _, dep := range childProg.Dependencies {
		c.recordDep(dep)
	}

	if childProg.Mode != "file" || childProg.TargetFile == "" {
		modeLabel := childProg.Mode
		if modeLabel == "" {
			modeLabel = "unspecified"
		}
		c.errorAt(pos, "add(%q) requires a file of type \"file\", but %q has type %q", displayPath, displayPath, modeLabel)
		return nil
	}

	return &AddedFileItem{
		SourceFile: targetPath,
		TargetFile: childProg.TargetFile,
		FileIntent: childProg.FileIntent,
		Contexts:   childProg.Contexts,
		Embeds:     childProg.Embeds,
		Rules:      childProg.Rules,
		Avoids:     childProg.Avoids,
		Items:      childProg.Items,
	}
}

func (c *checker) handleParam(stmt *ast.ParamStmt, sc *scope) {
	if c.declaredParams[stmt.Name] {
		c.errorAt(stmt.Position, "duplicate 'param' %q", stmt.Name)
		return
	}
	c.declaredParams[stmt.Name] = true
	c.knownParams[stmt.Name] = true

	var defVal string
	var defOK bool
	if stmt.Default != nil {
		defVal, defOK = c.evalString(stmt.Default, sc)
	}

	if override, ok := c.vars[stmt.Name]; ok {
		sc.set(stmt.Name, stringVal{val: override})
		return
	}
	if stmt.Default != nil {
		if defOK {
			sc.set(stmt.Name, stringVal{val: defVal})
		}
		return
	}
	c.errorAt(stmt.Position, "missing required param %q (pass --var %s=<value>)", stmt.Name, stmt.Name)
}

func (c *checker) pathExists(rawPath, curFile string) bool {
	if strings.ContainsAny(rawPath, "*?[") {
		matches, err := c.glob(rawPath)
		if err == nil && len(matches) > 0 {
			return true
		}
		if !filepath.IsAbs(rawPath) {
			rel := filepath.Join(filepath.Dir(curFile), rawPath)
			if matches, err := c.glob(rel); err == nil && len(matches) > 0 {
				return true
			}
		}
		return false
	}
	if _, err := c.stat(rawPath); err == nil {
		return true
	}
	if !filepath.IsAbs(rawPath) {
		dir := filepath.Dir(curFile)
		if dir != "." && dir != "" {
			if _, err := c.stat(filepath.Join(dir, rawPath)); err == nil {
				return true
			}
		}
	}
	return false
}

func (c *checker) inActiveStack(path string) bool {
	for _, p := range c.activeStack {
		if p == path {
			return true
		}
	}
	return false
}

func (c *checker) finalizeDeferredPrompts(items []PlanItem) []PlanItem {
	out := make([]PlanItem, 0, len(items))
	for _, item := range items {
		switch it := item.(type) {
		case *deferredPromptSlot:
			if it.decl.Proceeded {
				continue
			}
			c.warnAt(it.decl.Pos, "prompt %q was declared without calling .proceed(); emitting it in-place (call %s.proceed() to control placement, or use --strict)", it.decl.Name, it.decl.Name)
			out = append(out, &PromptStep{
				Instruction:  it.val.instruction,
				Contexts:     append([]string(nil), it.val.contexts...),
				Expectations: append([]string(nil), it.val.expectations...),
			})
		case *deferredCodeSlot:
			if it.decl.Proceeded {
				continue
			}
			c.warnAt(it.decl.Pos, "code snippet %q was declared without calling .proceed(); emitting it in-place (call %s.proceed() to control placement, or use --strict)", it.decl.Name, it.decl.Name)
			out = append(out, &CodeStep{
				Language:     it.val.language,
				Body:         it.val.body,
				Contexts:     append([]string(nil), it.val.contexts...),
				Expectations: append([]string(nil), it.val.expectations...),
			})
		case *SectionItem:
			it.Items = c.finalizeDeferredPrompts(it.Items)
			out = append(out, it)
		case *IfStep:
			it.Then = c.finalizeDeferredPrompts(it.Then)
			it.Else = c.finalizeDeferredPrompts(it.Else)
			out = append(out, it)
		case *ForStep:
			it.Body = c.finalizeDeferredPrompts(it.Body)
			out = append(out, it)
		default:
			out = append(out, item)
		}
	}
	return out
}

func (c *checker) evalString(expr ast.Expr, sc *scope) (string, bool) {
	v, ok := c.evalExpr(expr, sc)
	if !ok {
		return "", false
	}
	sv, ok := v.(stringVal)
	if !ok {
		c.errorAt(expr.Pos(), "expected a string expression")
		return "", false
	}
	return sv.val, true
}

func (c *checker) evalExpr(expr ast.Expr, sc *scope) (value, bool) {
	switch e := expr.(type) {
	case *ast.StringLit:
		s, ok := c.interpolate(e.Position, e.Value, sc)
		if !ok {
			return nil, false
		}
		return stringVal{val: s}, true

	case *ast.IdentExpr:
		v, ok := sc.lookup(e.Name)
		if !ok {
			c.errorAt(e.Position, "undefined identifier %q", e.Name)
			return nil, false
		}
		return v, true

	case *ast.PromptExpr:
		text, ok := c.evalString(e.Text, sc)
		if !ok {
			return nil, false
		}
		if strings.TrimSpace(text) == "" {
			c.errorAt(e.Position, "prompt() instruction cannot be empty")
			return nil, false
		}
		return promptVal{instruction: text}, true

	case *ast.CodeExpr:
		var lang string
		if e.Language != nil {
			var ok bool
			lang, ok = c.evalString(e.Language, sc)
			if !ok {
				return nil, false
			}
		}
		if strings.TrimSpace(e.Body) == "" {
			c.errorAt(e.Position, "code block body cannot be empty")
			return nil, false
		}
		return codeVal{language: lang, body: e.Body}, true

	case *ast.ConcatExpr:
		left, ok := c.evalString(e.Left, sc)
		if !ok {
			return nil, false
		}
		right, ok := c.evalString(e.Right, sc)
		if !ok {
			return nil, false
		}
		return stringVal{val: left + right}, true

	case *ast.MethodCallExpr:
		recv, ok := c.evalExpr(e.Receiver, sc)
		if !ok {
			return nil, false
		}
		switch v := recv.(type) {
		case promptVal:
			return c.evalPromptMethod(v, e, sc)
		case codeVal:
			return c.evalCodeMethod(v, e, sc)
		default:
			c.errorAt(e.Position, "cannot call .%s() on a non-prompt/non-code value", e.Method)
			return nil, false
		}

	case *ast.CallExpr:
		if c.templates[e.Name] != nil {
			c.errorAt(e.Position, "template %q expands to steps and cannot be used as a value", e.Name)
		} else {
			c.errorAt(e.Position, "undefined template or function %q", e.Name)
		}
		return nil, false

	default:
		c.errorAt(expr.Pos(), "unsupported expression")
		return nil, false
	}
}

func (c *checker) evalPromptMethod(pv promptVal, call *ast.MethodCallExpr, sc *scope) (value, bool) {
	switch call.Method {
	case "with":
		if len(call.Args) == 0 {
			c.errorAt(call.Position, ".with() requires at least 1 context string argument")
			return nil, false
		}
		contexts := append([]string(nil), pv.contexts...)
		for _, arg := range call.Args {
			s, ok := c.evalString(arg, sc)
			if !ok {
				return nil, false
			}
			contexts = append(contexts, s)
		}
		return promptVal{
			instruction:  pv.instruction,
			contexts:     contexts,
			expectations: append([]string(nil), pv.expectations...),
			decl:         pv.decl,
		}, true

	case "expect":
		if len(call.Args) != 1 {
			c.errorAt(call.Position, ".expect() requires exactly 1 string argument, got %d", len(call.Args))
			return nil, false
		}
		s, ok := c.evalString(call.Args[0], sc)
		if !ok {
			return nil, false
		}
		exps := append([]string(nil), pv.expectations...)
		exps = append(exps, s)
		return promptVal{
			instruction:  pv.instruction,
			contexts:     append([]string(nil), pv.contexts...),
			expectations: exps,
			decl:         pv.decl,
		}, true

	case "proceed":
		if len(call.Args) > 1 {
			c.errorAt(call.Position, ".proceed() accepts at most 1 argument, got %d", len(call.Args))
			return nil, false
		}
		var further string
		if len(call.Args) == 1 {
			var ok bool
			further, ok = c.evalString(call.Args[0], sc)
			if !ok {
				return nil, false
			}
		}
		if pv.decl != nil {
			pv.decl.Proceeded = true
		}
		return executedVal{
			step: &PromptStep{
				Instruction:  pv.instruction,
				Further:      further,
				Contexts:     append([]string(nil), pv.contexts...),
				Expectations: append([]string(nil), pv.expectations...),
			},
		}, true

	default:
		c.errorAt(call.Position, "unknown prompt method .%s()", call.Method)
		return nil, false
	}
}

func (c *checker) evalCodeMethod(cv codeVal, call *ast.MethodCallExpr, sc *scope) (value, bool) {
	switch call.Method {
	case "with":
		if len(call.Args) == 0 {
			c.errorAt(call.Position, ".with() requires at least 1 context string argument")
			return nil, false
		}
		contexts := append([]string(nil), cv.contexts...)
		for _, arg := range call.Args {
			s, ok := c.evalString(arg, sc)
			if !ok {
				return nil, false
			}
			contexts = append(contexts, s)
		}
		return codeVal{
			language:     cv.language,
			body:         cv.body,
			contexts:     contexts,
			expectations: append([]string(nil), cv.expectations...),
			decl:         cv.decl,
		}, true

	case "expect":
		if len(call.Args) != 1 {
			c.errorAt(call.Position, ".expect() requires exactly 1 string argument, got %d", len(call.Args))
			return nil, false
		}
		s, ok := c.evalString(call.Args[0], sc)
		if !ok {
			return nil, false
		}
		exps := append([]string(nil), cv.expectations...)
		exps = append(exps, s)
		return codeVal{
			language:     cv.language,
			body:         cv.body,
			contexts:     append([]string(nil), cv.contexts...),
			expectations: exps,
			decl:         cv.decl,
		}, true

	case "proceed":
		if len(call.Args) > 1 {
			c.errorAt(call.Position, ".proceed() accepts at most 1 argument, got %d", len(call.Args))
			return nil, false
		}
		var further string
		if len(call.Args) == 1 {
			var ok bool
			further, ok = c.evalString(call.Args[0], sc)
			if !ok {
				return nil, false
			}
		}
		if cv.decl != nil {
			cv.decl.Proceeded = true
		}
		return executedVal{
			step: &CodeStep{
				Language:     cv.language,
				Body:         cv.body,
				Further:      further,
				Contexts:     append([]string(nil), cv.contexts...),
				Expectations: append([]string(nil), cv.expectations...),
			},
		}, true

	default:
		c.errorAt(call.Position, "unknown code snippet method .%s()", call.Method)
		return nil, false
	}
}

func (c *checker) interpolate(pos token.Position, raw string, sc *scope) (string, bool) {
	if !strings.Contains(raw, "$") {
		return raw, true
	}

	var sb strings.Builder
	i := 0
	for i < len(raw) {
		// Escaped \${ -> literal ${
		if i+2 < len(raw) && raw[i] == '\\' && raw[i+1] == '$' && raw[i+2] == '{' {
			sb.WriteString("${")
			i += 3
			continue
		}
		if i+1 < len(raw) && raw[i] == '$' && raw[i+1] == '{' {
			end := strings.IndexByte(raw[i+2:], '}')
			if end == -1 {
				c.errorAt(pos, "unclosed '${' interpolation in string")
				return "", false
			}
			ident := raw[i+2 : i+2+end]
			if !isValidIdent(ident) {
				c.errorAt(pos, "invalid variable name %q in string interpolation", ident)
				return "", false
			}
			val, ok := sc.lookup(ident)
			if !ok {
				c.errorAt(pos, "undefined variable %q in string interpolation", ident)
				return "", false
			}
			sv, ok := val.(stringVal)
			if !ok {
				c.errorAt(pos, "cannot interpolate non-string variable %q into string", ident)
				return "", false
			}
			sb.WriteString(sv.val)
			i = i + 2 + end + 1
			continue
		}
		sb.WriteByte(raw[i])
		i++
	}
	return sb.String(), true
}

func isValidIdent(s string) bool {
	if s == "" {
		return false
	}
	for idx, r := range s {
		if idx == 0 {
			if r != '_' && !unicode.IsLetter(r) {
				return false
			}
		} else {
			if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return false
			}
		}
	}
	return true
}

// HasErrors returns true if any diagnostic has severity "error".
func HasErrors(diags []Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == "error" {
			return true
		}
	}
	return false
}
