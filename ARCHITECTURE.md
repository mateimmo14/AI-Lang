# AI-Lang (`alang`) Architecture Guide

> Reference for AI agents and contributors working in `github.com/mateimmo14/AI-Lang`.

AI-Lang (`alang`) is a **zero-dependency Go compiler** (standard library only, currently `v0.3.0`) that compiles indentation-scoped `.al` specification files into deterministic, top-to-bottom execution sheets (`markdown`, `xml`, or `compact`) for AI coding agents.

---

## 1. Repository Layout

```text
.
├── cmd/alang/                  # CLI entrypoint & command implementations
│   ├── main.go                 # Subcommand router, flag parsing/reordering, build/check/copy/stats/diff/watch/init
│   ├── watch.go                # Polling watch loop (`Watch` / `alang watch`) with Ctrl+C signal handling
│   ├── clipboard.go            # Cross-platform clipboard runner (wl-copy, xclip, xsel, pbcopy)
│   ├── diff.go                 # Zero-dependency LCS unified diff generator for `alang diff`
│   └── main_test.go            # End-to-end CLI tests (temp dirs, mock clipboard hooks, watch loop)
├── internal/
│   ├── token/token.go          # Token types, keyword lookup table, source Position (file:line:column)
│   ├── lexer/                  # Python-style indentation lexer + raw `code` block scanner
│   ├── ast/ast.go              # AST interfaces (Node, Stmt, Expr) and all node definitions
│   ├── parser/                 # Recursive-descent parser with line-based error recovery
│   ├── checker/                # Semantic analyzer, module/glob loader, template expander, IR builder
│   └── compiler/               # Output emitters (Markdown, XML, Compact) + token/size stats
│       ├── compiler.go         # Format parsing, filename resolution, and all 3 renderers
│       └── stats.go            # ~4 chars/token estimator and cross-format metrics collector
├── docs/                       # User-facing documentation & language reference
├── examples/                   # Runnable `.al` examples (single-file, imports, params, globs, templates)
│   └── specs/                  # Child specs and `schema.sql` used by `examples/glob_project.al`
├── editors/
│   ├── nvim/                   # Neovim plugin (ftdetect, ftplugin, indent, syntax, Lua commands)
│   └── vscode/                 # VS Code TextMate grammar & language configuration
├── man/man1/alang.1            # Manual page (`man alang`)
└── go.mod                      # Module definition (zero external dependencies)
```

---

## 2. Compilation Pipeline

Every command that processes an `.al` file flows through the same linear, purely functional compiler pipeline:

```text
  file.al (source text)
        │
        ▼
┌───────────────────┐
│  internal/lexer   │  Normalizes CRLF/CR, tracks indentStack & parenDepth,
│  lexer.Tokenize   │  emits INDENT/DEDENT/NEWLINE and captures `code:` RAW_BLOCKs.
└─────────┬─────────┘
          │ []token.Token
          ▼
┌───────────────────┐
│  internal/parser  │  Recursive-descent parser producing *ast.Program.
│  parser.Parse     │  Recovers to next line on syntax errors to report multiple issues.
└─────────┬─────────┘
          │ *ast.Program
          ▼
┌───────────────────┐
│  internal/checker │  Pre-scans type/name/param, resolves imports/add()/embed/templates,
│  CheckFileWith-   │  interpolates ${var}, validates rules/modes/paths, finalizes
│  Options          │  deferred prompts, and emits diagnostics (errors & warnings).
└─────────┬─────────┘
          │ *checker.ResolvedProgram + []checker.Diagnostic
          ▼
┌───────────────────┐
│ internal/compiler │  Deterministically renders ResolvedProgram into:
│ CompileWithFormat │  - markdown (default, .md)
│ CollectStats      │  - xml (.xml)
└─────────┬─────────┘  - compact (.md)
          │ (output string, stepCount) / ProgramStats
          ▼
┌───────────────────┐
│     cmd/alang     │  Writes file, prints stdout, copies to clipboard, prints unified
│                   │  diff against disk, or renders stats table.
└───────────────────┘
```

---

## 3. Package-by-Package Reference

### 3.1 `internal/token`
- **`Position`**: `{File, Line, Column}` (1-based). Formats as `file:line:column` (used by diagnostics and parsed by the Neovim plugin's quickfix matcher).
- **`Type`**: Structural tokens (`NEWLINE`, `INDENT`, `DEDENT`, `EOF`, `ILLEGAL`), literals (`IDENT`, `INT`, `STRING`, `RAW_BLOCK`), punctuation (`=`, `:`, `.`, `,`, `(`, `)`, `+`, `-`), and 23 reserved keywords (`type`, `file`, `run`, `name`, `import`, `function`, `step`, `prompt`, `context`, `as`, `rule`, `note`, `verify`, `code`, `if`, `else`, `for`, `add`, `embed`, `avoid`, `template`, `param`, `do`).
- Note: `new`/`edit` (in `type new file` / `type edit file`) and `lines`/`line` (in `embed ... lines 10-20`) are **contextual identifiers**, not reserved keywords.

### 3.2 `internal/lexer`
- **Line & Indentation Handling**:
  - Normalizes `\r\n` and `\r` to `\n`.
  - Uses `indentStack` initialized to `[0]`. Spaces count as 1 column; tabs expand to 4 columns.
  - Blank lines and `#` comment-only lines are ignored for indentation calculations.
  - Inside parentheses (`parenDepth > 0`), newlines and indentation are suppressed, enabling multiline method chains and calls.
  - Dedents that do not match an entry in `indentStack` produce an `ILLEGAL` token (`inconsistent dedent`).
  - `finishEOF()` flushes a trailing `NEWLINE` (if needed), pops remaining `DEDENT`s, and emits `EOF`.
- **Raw Code Blocks (`RAW_BLOCK`)**:
  - Tracks `lineFirstToken`, `lineIndent`, and `lineStartedWithCode`.
  - When `:` appears at `parenDepth == 0` on a line that started with `code` and the rest of the line is blank/comment, `readRawBlock(l.lineIndent)` consumes all subsequent lines indented strictly deeper than `lineIndent` (preserving interleaved blank lines), trims trailing blank lines, strips the minimum common indentation across non-blank lines, and queues `RAW_BLOCK` + `NEWLINE`.
- **String Literals**:
  - Supports `'...'`, `"..."`, `'''...'''`, and `"""..."""` (multi-line triple-quoted strings strip a single immediate leading newline, drop closing-line indentation, and dedent common leading indentation via `dedentTripleString`).
  - Raw code blocks (`RAW_BLOCK`) trigger for both standalone `code [<lang>]:` and assigned `var = code [<lang>]:` (at `parenDepth == 0`).
  - Standard escapes (`\n`, `\t`, `\r`, `\\`, `\"`, `\'`) are unescaped, **except `\$`**, which is preserved literally as `\$` so the checker can distinguish escaped `\${var}` from `${var}` interpolation.

### 3.3 `internal/ast`
- Three core interfaces: `Node` (`Pos() token.Position`), `Stmt`, and `Expr`.
- **Root**: `Program{File, Stmts}`.
- **19 `Stmt` types**:
  - Directives/Declarations: `NameStmt`, `ParamStmt`, `TypeStmt` (`Mode`: `"file"|"run"`, `Intent`: `""|"new"|"edit"`), `ImportStmt`, `AddStmt`, `TemplateStmt`.
  - Context/Rules/Content: `ContextStmt`, `EmbedStmt`, `RuleStmt`, `AvoidStmt`, `NoteStmt`, `RunStmt`, `VerifyStmt`, `CodeStmt`.
  - Blocks/Control Flow: `FunctionStmt`, `StepStmt`, `IfStmt`, `ForStmt`.
  - Bindings/Actions: `AssignStmt`, `ExprStmt`.
- **19+ `Stmt` types**: including `DoStmt` (`do <expr>`).
- **7 `Expr` types**: `StringLit`, `IdentExpr`, `PromptExpr`, `CodeExpr`, `MethodCallExpr`, `ConcatExpr`, `CallExpr`.

### 3.4 `internal/parser`
- Entrypoint: `Parse(file, src string) (*ast.Program, []ParseError)`.
- Runs `lexer.Tokenize` first; on lex failure, returns `nil` and a single `ParseError`.
- Statement dispatch in `parseStmt()` is LL(1), with 1-token lookahead (`p.peek(1)`) for `IDENT = ...` (`AssignStmt`) and `type new/edit file ...` (`TypeStmt`).
- **Expression precedence** (lowest to highest):
  1. `parseExpr`: left-associative `+` string concatenation (`ConcatExpr`).
  2. `parsePostfix`: chained `.method(args...)` (`MethodCallExpr`).
  3. `parsePrimary`: string literals, `prompt(expr)`, template calls `ident(args...)`, variable references `ident`, and parenthesized `(expr)`.
- **Special syntax handled in parser**:
  - `function` supports dotted names (e.g., `function Server.Start:`).
  - `code` supports four forms: `code:` (raw block), `code <lang>:` (raw block), `code <lang> "<inline>"`, and `code "<inline>"`.
  - `template name(p1, p2):` checks for duplicate parameter names at parse time.
- Error recovery: `syncToNextLine()` skips to `NEWLINE`, `DEDENT`, or `EOF` so multiple syntax errors can be collected in one pass.

### 3.5 `internal/checker`
The checker validates semantics, evaluates compile-time constructs, and produces the compiler IR (`*ResolvedProgram`).

- **Dependency Injection (`CheckOptions`)**:
  - `Loader FileLoader` (defaults to `OSFileLoader`)
  - `Glob GlobFunc` (defaults to `filepath.Glob`)
  - `Stat StatFunc` (defaults to `os.Stat`)
  - `Vars map[string]string` (from `--var key=value`)
  - `VerifyPaths bool` (from `--verify-paths`)
  - These hooks allow unit tests in `checker_test.go` to test imports, embeds, globs, and `--verify-paths` purely in memory without touching disk.

- **Resolved IR (`ResolvedProgram` & `PlanItem`)**:
  - `ResolvedProgram` stores file metadata (`SourceFile`, `OutputName`, `Mode`, `FileIntent`, `TargetFile`), top-level collections (`Contexts`, `Embeds`, `Rules`, `Avoids`), and ordered `Items []PlanItem`.
  - `PlanItem` implementations: `SectionItem` (`"function"` or `"step"`), `AddedFileItem`, `PromptStep`, `CodeStep`, `ContextStep`, `EmbedStep`, `RuleStep`, `AvoidStep`, `NoteStep`, `RunStep`, `VerifyStep`, `IfStep`, `ForStep` (plus internal `deferredPromptSlot` removed before returning).

- **Checking Phases (`checkEntry`)**:
  1. **Parse** the entry file; convert `ParseError`s to error `Diagnostic`s.
  2. **Pre-scan** top-level `TypeStmt`, `NameStmt`, and `ParamStmt`:
     - Rejects duplicate `type` or `name` directives; errors if `type` is missing.
     - Binds `param` declarations into `rootScope` immediately so earlier lines like `type new file "cmd/${service}/main.go"` can reference a `param service` declared below them.
  3. **Walk statements (`checkStmtList`)** in top-to-bottom order with lexical `scope` chains (`newScope(parent)`).
  4. **Finalize deferred prompts (`finalizeDeferredPrompts`)**: walks the plan tree recursively; drops `deferredPromptSlot`s where `decl.Proceeded == true`, or emits a warning and materializes the `PromptStep` in-place where `.proceed()` was never called.
  5. **Validate `--var` flags** (root file only, `!isChild`): errors on any `--var` key not found in `knownParams` (which aggregates params from the root file, its imports, and any `add()` child files).

- **Value Model**:
  - `stringVal`: evaluated string after `${var}` interpolation and `+` concatenation.
  - `promptVal`: immutable prompt builder holding `instruction`, `contexts`, `expectations`, and optional `*promptDecl` pointer. `.with(...)` and `.expect(...)` return new copies without mutating the original variable.
  - `executedVal`: returned by `.proceed([further])`; marks `decl.Proceeded = true` and produces a `PromptStep`. Cannot be assigned to a variable or passed as a template argument.

- **Composition Mechanisms**:
  - **`import "<path>"`**: Top-level only. Resolves relative to the importing file's directory, guards against cycles (`activeStack`), and deduplicates via `imported[targetPath]`. Executes in the caller's scope with `isImport = true`: collects `context`, `embed`, `rule`, `avoid`, `param`, `template`, and variable bindings (including prompt variables without `decl`, so unused imported prompts never warn), while ignoring `type`/`name` (with warning) and discarding executable steps (`note`, `run`, `verify`, `code`, `function`, `step`, `if`, `for`, `.proceed()`). `add()` is forbidden inside imported files.
  - **`add("<path_or_glob>")`**: Allowed only in `type run` (and not inside imports). If the path contains `*`, `?`, or `[`, expands via `Glob` and sorts matches lexicographically for deterministic output. Each target is compiled in a **fresh, isolated child `checker`** (`isChild = true`) that shares `loader`, `glob`, `stat`, `vars`, `verifyPaths`, and extends `activeStack` for cycle detection. Target must have `Mode == "file"` and a non-empty `TargetFile`. Its `knownParams` are merged back into the parent so `--var` overrides for child params are accepted.
  - **`template name(p1, ...):`**: Top-level only, stored in `c.templates`. Invoked as a statement (`ExprStmt` containing `*ast.CallExpr`). Expands its body in a scope whose **parent is `c.rootScope`** (not the caller's local block scope), with parameters bound to evaluated arguments and `curFile` set to `tmpl.File` (so relative paths in `embed`/`add` resolve relative to the template's defining file). Recursive expansion is caught via `templateStack`.
  - **`embed "<path>" [as "..."] [lines <start>-<end>]`**: Reads file content at compile time relative to `curFile`, normalizes `\r\n`/`\r` to `\n`, optionally slices 1-based inclusive line ranges (`lines 10-20`, `line 10`, `lines "${var}"`, or `"<path>:10-20"`), records the file in `ResolvedProgram.Dependencies`, and infers code-fence language from extension via `inferLang()`.

### 3.6 `internal/compiler`
- **Formats**: `FormatMarkdown` (`"markdown"`/`"md"`/`""`), `FormatXML` (`"xml"`), `FormatCompact` (`"compact"`).
- **Filename Resolution (`OutputFilenameForFormat`)**: Uses `prog.OutputName` (default `"PROMPT"`), appends `.md` (markdown/compact) or `.xml` (xml), and swaps `.md` <-> `.xml` if the user explicitly included an extension that doesn't match the requested format.
- **Generator State**: `generator` tracks `stepNum` (sequentially incremented for top-level executable items, not inside `if`/`for` sub-items), `activeTarget` (swapped temporarily while rendering an `AddedFileItem`), `addedTargets`, `runChecks`, and `verifyChecks` (accumulated during rendering to populate the Final Checklist).
- **Markdown Renderer**:
  - Top-level/section items render as `#### Step N` headings (`renderMarkdownItems`); items nested inside `if`/`for` render as indented bullet lists (`renderMarkdownSubItems`) without incrementing `stepNum`.
  - `writeFencedCode` dynamically grows the backtick fence (` ``` `, ```` ```` ````, etc.) if the body contains triple backticks.
  - Non-step inline directives (`rule`, `avoid`, `note`) render as blockquotes (`> **Rule:** ...`) without incrementing `stepNum`.
- **XML Renderer**:
  - Root `<execution_sheet>` with `<directive>`, `<context>`, `<embedded_files>`, `<rules>`, `<do_not>`, `<plan>`, and `<final_checklist>`.
  - Code and embedded files are wrapped in CDATA with safe `]]>` splitting (`xmlCDATA`).
- **Compact Renderer**:
  - Token-minimized plain-text format (`EXECUTION_SHEET`, `DIRECTIVE:`, `CONTEXT:`, `RULES:`, `AVOID:`, `STEPS:`, `CHECKLIST:`).
- **Stats (`stats.go`)**:
  - `EstimateTokens(text)` uses `(len(text) + 3) / 4` (~4 chars per token).
  - `CollectStats(prog)` compiles `prog` across all three formats and reports bytes, lines, estimated tokens, step count, embedded file count, and embedded byte total.

### 3.7 `cmd/alang`
- **Command Dispatch (`main.go`)**:
  - `build` (also the default when `args[0]` isn't a known subcommand, enabling `alang file.al [flags]`), `check`, `copy`, `stats`, `diff`, `watch`, `init`, `version`, `help`.
  - `reorderFlags(args, valueFlags)` moves flags before positional arguments so Go's standard `flag.FlagSet` accepts flags both before and after `<file.al>`. **Important**: any new flag that takes a value must be added to the `valueFlags` map in the corresponding subcommand handler.
  - `resolveOutputPath` treats `-o` as a directory if it ends with `/` or `os.PathSeparator`, or if `os.Stat` reports an existing directory; otherwise writes directly to `-o`.
  - Exit codes: `0` on success (and `diff` when up-to-date), `1` on errors, `--strict` warnings, missing files, or `diff` drift.
- **Watch (`watch.go`)**:
  - `Watch(file string, buildArgs ...string) error` and `runWatch` compile immediately, track `entry` plus `prog.Dependencies`, poll with `fileFingerprint` (mtime, size, and SHA-256 for files ≤ 1 MiB) at `--interval` (default `300ms`), rebuild on changes (staying alive on compile errors), and exit cleanly on `SIGINT`/`SIGTERM` (Ctrl+C).
- **Clipboard (`clipboard.go`)**:
  - Probes external tools in fixed priority order: `wl-copy` -> `xclip -selection clipboard` -> `xsel --clipboard --input` -> `pbcopy`.
  - Leaves `cmd.Stdout = nil` (critical for `wl-copy` so it doesn't hang waiting on pipe EOF).
  - Exposes package-level `clipboardLookPath` and `clipboardRunner` variables for unit testing.
- **Unified Diff (`diff.go`)**:
  - Pure-Go DP LCS diff (`lcsDiff`) emitting standard unified diff hunks (`@@ -oldStart,oldCount +newStart,newCount @@`) with 3 lines of context.

---

## 4. Key Language & Semantic Invariants

Agents modifying the compiler should preserve these behavioral guarantees:

1. **Top-Level vs. Block-Level Directives**:
   - `context`, `embed`, `rule`, and `avoid` at top level populate `ResolvedProgram.{Contexts,Embeds,Rules,Avoids}` (rendered in dedicated header sections).
   - Inside blocks (`function`, `step`, `if`, `for`, `template`), they become ordered `PlanItem` steps (`ContextStep`, `EmbedStep`, `RuleStep`, `AvoidStep`).
2. **Mode Enforcement**:
   - `type file "<target>"` (with optional `new` or `edit` intent): allows `function` blocks (non-nested), disallows `add()`.
   - `type run`: disallows `function` blocks (use `step "<title>":`), allows `add()`.
3. **Deferred Prompt Placement**:
   - `x = prompt("...")` records a `deferredPromptSlot` at its declaration site.
   - Calling `x.proceed(...)` later emits the `PromptStep` at the `.proceed()` call site and suppresses the declaration slot.
   - If `x.proceed()` is never called in a non-imported file, `finalizeDeferredPrompts` emits a warning and materializes the prompt at the declaration site.
   - `--strict` turns warnings (including un-proceeded prompts and ignored `type`/`name` in imports) into non-zero exit failures.
4. **String Interpolation vs. Raw Code**:
   - `${var}` interpolation runs on all `StringLit` expressions (`prompt`, `rule`, `avoid`, `run`, `verify`, `type file`, `name`, `add`, `embed`, etc.). Only `stringVal` variables can be interpolated; `\${var}` produces literal `${var}`.
   - Indented `code:` raw blocks (`RAW_BLOCK`) are stored verbatim in `CodeStmt.Body` and are **not** interpolated.
5. **Path Resolution Rules**:
   - `import`, `add`, and `embed` resolve relative paths against `filepath.Dir(curFile)` (the directory of the `.al` file containing the statement).
   - `--verify-paths` (`pathExists`) checks the path relative to the current working directory first, then falls back to `filepath.Dir(curFile)`. For `type edit file`, a missing target is an error; for `type new file`, an existing target is a warning.
6. **Diagnostic Format Contract**:
   - All diagnostics format as `<file>:<line>:<col>: <error|warning>: <message>` on `stderr`. `editors/nvim/lua/alang/init.lua` parses this exact pattern for quickfix integration.

---

## 5. Common Change Playbooks

### Adding a New Language Construct / Statement
1. **`internal/token/token.go`**: Add `Type` constant, entry in `typeNames`, and keyword in `keywords`.
2. **`internal/lexer/lexer.go`**: Only needed if the construct has custom lexical rules (like `code:` raw blocks).
3. **`internal/ast/ast.go`**: Define `<Name>Stmt` implementing `Pos()` and `stmtNode()`.
4. **`internal/parser/parser.go`**: Add case in `parseStmt()` and implement `parse<Name>Stmt()`.
5. **`internal/checker/checker.go`**: Add IR struct/field (implementing `PlanItem` if ordered), handle the AST node in `checkStmtList()` (consider `inBlock`, `isImport`, `resolved.Mode`, and `VerifyPaths`), and handle recursion in `finalizeDeferredPrompts()` if it contains child `PlanItem`s.
6. **`internal/compiler/compiler.go` & `stats.go`**: Render the new IR item in **all three** renderers (`renderMarkdownItems` + `renderMarkdownSubItems`, `renderXMLItems`, `renderCompactItems`), and update `countEmbedsInItems` in `stats.go` if it wraps nested `PlanItem`s.
7. **Tests**: Add unit tests across `lexer_test.go`, `parser_test.go`, `checker_test.go`, `compiler_test.go`, and `cmd/alang/main_test.go`.
8. **Docs & Editors**: Update `docs/`, `README.md`, `man/man1/alang.1`, `editors/nvim/syntax/al.vim`, and `editors/vscode/syntaxes/al.tmLanguage.json`.

### Adding a New CLI Flag or Subcommand
1. **`cmd/alang/main.go`**: Register the subcommand in `run()` and update `printUsage()`.
2. **Flag Reordering**: If a flag takes a value (non-boolean), you **must** add its name(s) (both short and long forms) to the `valueFlags` map passed to `reorderFlags(...)`; otherwise `alang file.al --myflag val` will misclassify `val` as a positional argument.
3. **Tests & Docs**: Cover the CLI behavior in `cmd/alang/main_test.go` and update `README.md` + `man/man1/alang.1`.

### Adding a New Output Format
1. **`internal/compiler/compiler.go`**: Add `Format` constant, handle it in `ParseFormat`, `OutputFilenameForFormat`, and `CompileWithFormat`, and implement the generator method.
2. **`internal/compiler/stats.go`**: Append the format to the `formats` slice in `CollectStats`.
3. **`cmd/alang/main.go` & `editors/nvim/lua/alang/init.lua`**: Update help text and preview filetype handling if needed.

---

## 6. Editor Integrations & Documentation

- **Neovim (`editors/nvim/`)**:
  - `ftdetect/al.lua`: Maps `*.al` to filetype `al`.
  - `ftplugin/al.lua`: Buffer-local settings and user commands `:AlangCheck`, `:AlangBuild`, `:AlangPreview`.
  - `lua/alang/init.lua`: Shells out to `alang check`, `alang <file> --format <fmt>`, and `alang <file> --stdout --format <fmt>`, parsing `stderr`/`stdout` diagnostics into the quickfix list.
  - `syntax/al.vim` & `indent/al.vim`: Syntax highlighting (including embedded languages inside `code "<lang>":`) and Python-style auto-indentation.
- **VS Code (`editors/vscode/`)**:
  - `package.json`, `language-configuration.json`, and `syntaxes/al.tmLanguage.json` provide `.al` language registration, auto-closing/commenting, and TextMate syntax highlighting with embedded language scopes.
- **Documentation**: `docs/language-reference.md`, `docs/builtins-and-blocks.md`, `docs/output-format.md`, `docs/getting-started.md`, `docs/examples.md`, and `man/man1/alang.1`.

---

## 7. Development & Verification Commands

```sh
# Run all unit and integration tests
go test -v ./...

# Static analysis
go vet ./...

# Build local binary
go build -o alang ./cmd/alang

# Smoke-test compilation on examples
go run ./cmd/alang check examples/full_fusion.al
go run ./cmd/alang stats examples/glob_project.al
go run ./cmd/alang build examples/release_service.al --var service=billing --stdout
```
