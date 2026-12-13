# AI-Lang (`alang`)

> **Makefile for `PROMPT.md`** — A zero-dependency Go compiler that turns modular `.al` specs (imports, templates, verbatim code blocks, rules, and checks) into deterministic, top-to-bottom Markdown / XML execution sheets for AI coding agents.

![AI-Lang side-by-side preview](docs/assets/preview.svg)

You write clean, indentation-scoped `.al` specs combining natural-language `prompt(...)` directives with target file modes, inline context & embedded reference files, hard rules & negative constraints (`avoid`), verbatim `code` blocks, parameterized `template` blocks, control flow, and verification gates. `alang` compiles them into structured **top-to-bottom** execution sheets (`PROMPT.md`, `<NAME>.md`, `.xml`, or compact format).

---

## Quick Install

Requires Go 1.24+ (zero external dependencies):

```sh
go install github.com/mateimmo14/AI-Lang/cmd/alang@latest
alang version
```

> Make sure `$(go env GOPATH)/bin` is on your `$PATH`.

### Build from Source & Man Page

```sh
git clone https://github.com/mateimmo14/AI-Lang.git
cd AI-Lang
go install ./cmd/alang

# Optional: install the `man alang` manual page
mkdir -p ~/.local/share/man/man1
ln -sf "$(pwd)/man/man1/alang.1" ~/.local/share/man/man1/alang.1
man alang
```

---

## Quick Examples

### 1. Single-File Spec with Deferred Prompts

```python
type file "main.go"

mux = prompt("Set up an http.ServeMux to handle services, name it mux")

function main:
    mux.proceed()
    setup_api = prompt("Read API.md and wire routes onto mux with middlewares")
    setup_api.proceed("inspect handlers in internal/ and write a separate Handle declaration for each endpoint")
    run "go test ./..."
    verify "All endpoints respond as documented in API.md"
```

Compile it:

```sh
alang main.al
```

That generates `PROMPT.md` with `mux` emitted inside `### Function: main` as **Step 1**, `setup_api` with its further instructions as **Step 2**, followed by command/verification checkpoints and a **Final Checklist**.

### 2. Custom Output Name

```python
name "UPDATE_DOCS"
type file "API.md"

prompt("Read the whole repo and update API.md").proceed()
```

Running `alang update_docs.al` writes `UPDATE_DOCS.md` instead of `PROMPT.md`.

### 3. Multi-File Orchestration, Templates, Embed & Avoid

```python
name "GLOB_BUILD"
type run

rule "Follow every file target and template step from top to bottom"
avoid "Do not skip verification gates or modify unrelated packages"

step "Implement Modular Specs":
    add("specs/*.al")

step "Test Suite":
    run "go test ./..."
    verify "All user and auth tests pass"
```

Inside `specs/users_api.al`:

```python
type new file "internal/users/handler.go"

embed "schema.sql" as "Users table schema"
avoid "Do not expose password hashes or internal SQL errors in HTTP responses"

template endpoint(method, path, action):
    prompt("Add ${method} ${path} route handler that performs ${action}").proceed()
    verify "${method} ${path} returns structured JSON and proper HTTP status codes"

function RegisterRoutes:
    endpoint("GET", "/users", "listing users from the users table")
    endpoint("POST", "/users", "creating a user with email validation")
```

---

## CLI Usage

```sh
alang <file.al> [flags]          # Compile <file.al> (shorthand for `alang build`)
alang build <file.al> [flags]    # Compile <file.al> into an execution sheet
alang copy <file.al> [flags]     # Compile and copy output to system clipboard
alang check <file.al> [flags]    # Validate syntax, imports, add(), params, and paths
alang stats <file.al> [flags]    # Show step count, embedded bytes, and token estimates
alang diff <file.al> [flags]     # Compare compiled output against file on disk
alang watch <file.al> [flags]    # Watch <file.al> & dependencies and rebuild on change
alang init [file.al] [flags]     # Scaffold a starter .al file
alang version                    # Print version (alang v0.3.0)
alang help                       # Show CLI help
```

### Build / Copy / Diff / Watch Flags

Flags can appear before or after `<file.al>`:

| Flag | Description |
|---|---|
| `-f`, `--format <fmt>` | Output format: `markdown` (default), `xml`, or `compact` |
| `-o <path>` | Output file path, or directory (uses `<name>.md` / `PROMPT.md` inside that directory) |
| `--out-dir <dir>` | Output directory when `-o` is omitted (default `.`) |
| `--var key=value` | Set or override a `param` value (repeatable) |
| `--verify-paths` | Verify `context` and target file paths exist on disk |
| `--stats` | Print step, embed, and token estimates after compiling (`build` / `watch`) |
| `--stdout` | Print compiled output to stdout instead of writing a file (`build`) |
| `--interval <dur>` | Poll interval for `watch` mode (default `300ms`) |
| `--strict` | Treat warnings (such as un-proceeded prompt variables) as errors |

---

## Language Cheat Sheet

| Construct | Purpose |
|---|---|
| `type file "<path>"` | Target a single file (`function` blocks allowed) |
| `type new file "<path>"` | Target a file to create from scratch |
| `type edit file "<path>"` | Target a file for surgical edits preserving unrelated code |
| `type run` | Multi-file / project mode (`function` disallowed; `add()` allowed) |
| `name "<NAME>"` | Output `<NAME>.md` (or `<NAME>.xml`) instead of `PROMPT.md` |
| `param <name> [= "..."]` | Declare required or defaultable CLI parameter (`--var`) |
| `import "<module.al>"` | Share `rule`, `avoid`, `context`, `embed`, `template`, vars, and prompts |
| `add("<file.al>" \| "<glob>")` | Embed `type file` specs inside `type run` (supports sorted globs) |
| `prompt("<text>")` | Create a prompt; chain `.with(...)`, `.expect(...)`, `.proceed([further])` |
| `do "<text>"` | Shorthand for `prompt("<text>").proceed()` (also works on prompt/code vars and `"""..."""`) |
| `function <name>:` | Parameterless orientation block (`type file` only) |
| `step "<title>":` | Named execution phase (`type file` and `type run`) |
| `template <name>(p1, ...):` | Reusable parameterized step block |
| `if "<cond>":` / `else:` | Conditional instructions in top-to-bottom order |
| `for "<iter>":` | Structured iteration over files, endpoints, or models |
| `context "<path>" [as "..."]` | Direct the agent to read a file or directory |
| `embed "<path>" [as "..."] [lines <start>-<end>]` | Inline a local file (or line range) in a fenced code block at compile time |
| `rule "<text>"` | Positive invariant or requirement |
| `avoid "<text>"` | Explicit negative constraint (`## Do Not`) |
| `code ["<lang>"]:` | Indented verbatim code block (can also be assigned `x = code "go":` and `.proceed()`ed) |
| `run "<cmd>"` | Shell command execution checkpoint |
| `verify "<check>"` | Verification assertion added to the Final Checklist |
| `note "<text>"` | Explanatory callout |
| `${var}` | String variable interpolation (escape with `\${var}`) |

---

## Editor Support

- **Neovim (`alang.nvim`)**: Filetype detection, Python-style indentation, syntax highlighting with embedded `code "<lang>":` blocks, and `:AlangCheck` / `:AlangBuild` / `:AlangPreview`. See [editors/nvim/README.md](editors/nvim/README.md).
- **VS Code**: TextMate grammar and language configuration in [editors/vscode/README.md](editors/vscode/README.md).

---

## Development & Documentation

Run all tests and static checks:

```sh
go test -v ./...
go vet ./...
```

Full documentation lives in [docs/](docs/README.md) and [man/man1/alang.1](man/man1/alang.1):

- [Getting Started](docs/getting-started.md)
- [Language Reference](docs/language-reference.md)
- [Built-ins & Blocks](docs/builtins-and-blocks.md)
- [Output Formats (`markdown`, `xml`, `compact`)](docs/output-format.md)
- [Examples & Patterns](docs/examples.md)

---

## License

Released under the [MIT License](LICENSE).
