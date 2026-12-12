# Language Reference

## Lexical Rules & Indentation

- **File extension:** `.al`
- **Line endings:** LF (`\n`) and CRLF (`\r\n`) are both supported.
- **Comments:** `#` starts a single-line comment outside strings and verbatim `code` blocks.
- **Indentation:** Python-style significant indentation defines block bodies (`function`, `step`, `if`, `else`, `for`, and indented `code:` blocks). Tabs count as 4 spaces; keep indentation consistent within a block.
- **Blank & whitespace-only lines:** Ignored for indentation tracking, including whitespace-only lines inside indented blocks.
- **Multi-line calls:** Inside parentheses `(...)`, newlines and indentation changes are ignored so long `prompt(...)` or chained method calls can span multiple lines cleanly.

## Top-Level Directives

### `type` (Required)

Every entry `.al` file (and every file included via `add()`) must declare exactly one `type` directive at the top level:

- **File mode:** `type file "<target-path>"` (or `type new file "<target-path>"` / `type edit file "<target-path>"`)
  Targets a specific file (for example `"main.go"` or `"API.md"`).
  - `type new file "..."` tells the agent to create the file from scratch.
  - `type edit file "..."` tells the agent to make surgical edits while preserving unrelated existing code.
  - Both `function` and `step` blocks are allowed. `add()` is not allowed in file mode.
- **Run mode:** `type run`
  Targets a whole project or multi-file workflow. `function` blocks are **not allowed** in run mode (use `step "<title>":` instead), and `add("<file.al>")` is allowed to embed `type file` specs.

### `name` (Optional)

```
name "UPDATE_DOCS"
```

Sets the output Markdown filename to `<NAME>.md` (here `UPDATE_DOCS.md`) instead of `PROMPT.md`. If `<NAME>` already ends in `.md`, `.md` is not duplicated. Useful for keeping multiple reusable specs in one repository (e.g., `UPDATE_DOCS.md`, `MIGRATE_DB.md`).

### `param` (CLI-Overridable Parameters)

Top-level `param` declarations let you parameterize a spec from the CLI using repeatable `--var key=value`:

```python
param service          # required: must be passed via --var service=<value>
param port = "8080"    # optional: defaults to "8080" unless overridden by --var port=<value>
```

- Passing `--var` for an undeclared `param` or omitting a required `param` is a compile error.
- Parameters bind as string variables in top-level scope and work with `${param}` interpolation (including inside `type file "cmd/${service}/main.go"`).

## Strings & Interpolation

AI-Lang supports single-quoted (`'...'`), double-quoted (`"..."`), and triple-quoted (`"""..."""` / `'''...'''`) string literals.

### Escape Sequences

- `\n` (newline), `\t` (tab), `\r` (carriage return)
- `\\` (backslash), `\"` (double quote), `\'` (single quote)
- `\${` (literal `${` without variable interpolation)

### String Concatenation (`+`)

```
msg = "Read " + doc_file + " carefully"
```

### Variable Interpolation (`${var}`)

Any string variable in lexical scope can be interpolated with `${var}`:

```
port = "8080"
prompt("Listen on :${port}").proceed()
```

- Only `${ident}` is interpolated. Bare braces `{...}` (such as Go structs or JSON) are left untouched.
- Interpolation is **not** performed inside `code` blocks so target-language code stays 100% verbatim.
- Referencing an undefined variable or a `prompt` variable inside `${...}` is a compile error.

## Variables & Scoping

- Bind strings or prompts with `=`:
  ```
  port = "8080"
  mux = prompt("Create an http.ServeMux named mux")
  ```
- Blocks (`function`, `step`, `if`, `else`, `for`) create lexical child scopes. Variables defined in an outer scope are visible inside inner blocks; assignments inside a block shadow or stay local to that block.
- Assigning the result of `.proceed()` to a variable is a compile error because `.proceed()` executes a prompt rather than returning a reusable value.

## Errors vs. Warnings

- **Errors** stop compilation and cause `alang` to exit with status 1:
  - Missing or duplicate `type` directive
  - Duplicate `name` directive
  - `function` block used when `type` is `run`
  - `add()` used when `type` is `file`, or targeting a file whose `type` is `run`
  - Circular `import` or `add()` chains
  - Missing required `param`, unknown `--var`, or missing `--verify-paths` path
  - Undefined identifier, undefined `${var}`, or invalid method/argument count
- **Warnings** are printed to `stderr` (and fail the build when `--strict` is passed):
  - Declaring `x = prompt("...")` in the entry file without ever calling `x.proceed()` (emits the prompt in-place at its declaration site for convenience).
  - Standalone string expressions without `note`, `rule`, or `prompt()`.
  - `name` or `type` directives inside an `import`ed module (ignored).
