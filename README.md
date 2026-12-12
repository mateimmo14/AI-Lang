# AI-Lang (`alang`)

**AI-Lang** is a language and Go compiler that fuses **real coding structure** with **vibe coding**. You write structured `.al` files combining natural-language `prompt(...)` instructions with typed targets, context files, invariant rules, verbatim `code` blocks, control flow, and verification gates—and `alang` compiles them into a clean, top-to-bottom `PROMPT.md` (or `<NAME>.md`) execution sheet for AI coding agents.

## Quick Example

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

Compile it with:

```sh
alang main.al
```

That generates `PROMPT.md` with sequential numbered steps ordered strictly top-to-bottom.

## Build & Install

```sh
go install ./cmd/alang
# or build locally:
go build -o alang ./cmd/alang
```

## Key Features

- **Simple CLI:** `alang file.al` compiles directly to `PROMPT.md` (or `<NAME>.md` when `name "<NAME>"` is set). Supports `--format markdown | xml | compact`.
- **File & Run Modes:**
  - `type file "<path>"`, `type new file "<path>"`, and `type edit file "<path>"` target a specific file with create/edit intent and allow `function <name>:` orientation blocks.
  - `type run` targets multi-file or project-wide tasks, disallows `function` blocks, and supports `add("<file.al>")` (including globs like `add("specs/*.al")`) to embed `type file` specs into one unified execution sheet.
- **Deferred or Inline Prompts:** Declare `p = prompt("...")` and execute it later via `p.proceed("extra instructions")`, or chain `.with(...)` and `.expect(...)`.
- **Parameterized Templates:** Define `template endpoint(method, path):` and call it across functions, steps, or imported modules.
- **Fusion Primitives:** `context`, `embed`, `rule`, `avoid`, verbatim `code "go":` blocks, `step`, `if`/`else`, `for`, `run`, `verify`, `note`, `import`, and `${var}` string interpolation.
- **Editor Plugins:** Ready-to-use syntax highlighting and commands for Neovim ([editors/nvim/](editors/nvim/README.md)) and VS Code ([editors/vscode/](editors/vscode/README.md)).
- **Zero External Dependencies:** Pure Go standard library.

## Documentation

See the full language documentation in [docs/](docs/README.md) or view the Unix manual page (`man alang`, source in [man/man1/alang.1](man/man1/alang.1)):

- [Getting Started](docs/getting-started.md)
- [Language Reference](docs/language-reference.md)
- [Built-ins & Blocks](docs/builtins-and-blocks.md)
- [Output Format (`PROMPT.md`)](docs/output-format.md)
- [Examples & Patterns](docs/examples.md)
