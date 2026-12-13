# Built-ins & Blocks

## Prompts & Prompt Methods

### `prompt("<instruction>")`

Creates a prompt instruction. You can either execute it immediately or store it in a variable and execute it later:

```
# Immediate execution
prompt("Read the whole repo and update API.md").proceed()

# Deferred execution
mux = prompt("Set up an http.ServeMux named mux")
function main:
    mux.proceed()
```

If a prompt variable is declared in the entry file and `.proceed()` is never called on it, `alang` emits it at its declaration site with a warning (unless `--strict` is enabled). Imported prompt variables never auto-emit or warn if unused.

### `do "<instruction>"` (and Multi-Line `"""..."""`)

Concise shorthand for `prompt("<instruction>").proceed()` (or `.proceed()` on an existing prompt/code variable). Triple-quoted strings (`"""..."""` / `'''...'''`) automatically strip common leading indentation so multi-line prompts format cleanly:

```python
do 'add dark mode'

do """
    Decode and validate the JSON request body.
    Return 400 with structured JSON on invalid payloads.
"""
```

### `.proceed([further])`

Schedules the prompt for execution at the current position in the top-to-bottom plan. Accepts an optional string of further implementation details:

```
setup_api.proceed("inspect all handlers in internal/ and register each route separately")
```

### `.with(<context1>, [<context2>, ...])`

Attaches additional context files or symbols to a specific invocation without mutating the base prompt variable:

```
base.with("API.md", "internal/auth.go").proceed()
```

### `.expect("<outcome>")`

Attaches an expected outcome / acceptance criterion to a prompt:

```
base.expect("GET /healthz returns 200 OK").proceed()
```

## Structural Blocks

### `function <name>:` (File mode only)

Groups steps under a named function or method (`function main:`, `function Server.Start:`) for clear orientation inside the target file. Takes no parameters, cannot be nested, and is **disallowed** when `type` is `run`.

### `step "<title>":`

Groups related steps under a named phase heading (`### Section: <title>`). Works in both `type file` and `type run`.

### `if "<condition>":` / `else:`

Expresses conditional instructions for the agent without breaking top-to-bottom ordering:

```
if "TLS_CERT and TLS_KEY are set":
    prompt("Start server with ListenAndServeTLS").proceed()
else:
    prompt("Start server with ListenAndServe").proceed()
```

### `for "<iterator>":`

Expresses structured iteration over files, endpoints, or models:

```
for "each handler in internal/handlers":
    verify "returns structured JSON error responses"
```

### `template <name>(<param1>, <param2>, ...):`

Defines a parameterized, reusable step block at the top level. Calling `<name>(arg1, arg2)` expands the template's body inline at the call site, substituting each parameter into `${param}` (and supporting both string and `prompt` arguments). Templates can be shared across files via `import`:

```python
template endpoint(method, path, handler):
    prompt("Register ${method} ${path} calling ${handler}").proceed()
    verify "${method} ${path} returns structured JSON"

function main:
    endpoint("GET", "/users", "handlers.ListUsers")
    endpoint("POST", "/users", "handlers.CreateUser")
```

Wrong argument counts and recursive template calls are rejected at compile time.

## Real-Coding Rigor Directives

### `param <name> [= "<default>"]`

Declares a top-level parameter that can be set or overridden from the CLI with `--var name=value`. Without a default, the parameter is required at compile time.

### `code [<lang>]:` and `code [<lang>] """..."""`

Embeds **verbatim** source code that the agent must include as written. Inside an indented `code` block, `#`, `//`, `{...}`, quotes, and `${...}` are preserved untouched (only the common leading indentation is stripped).

You can emit `code` inline or assign it to a variable and place it with `.with(...)`, `.expect(...)`, and `.proceed([further])`:

```python
json_err = code "go":
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusBadRequest)
    json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})

function CreateUser:
    do "Decode and validate the JSON request body"
    json_err.proceed("use this whenever validation fails")
```

### `context "<target>" [as "<note>"]`

Tells the agent which files, docs, or directories to read. Top-level `context` statements appear in `## Context to Read First`; block-level `context` statements become numbered steps at their exact position.

### `embed "<path>" [as "<note>"] [lines <start>-<end>]`

Reads `<path>` at compile time (relative to the current `.al` file) and injects its contents directly into the compiled output inside a syntax-highlighted fenced block. Useful when pasting `PROMPT.md` into web chats or agents without filesystem access:

```python
embed "schema.sql" as "Users table schema"
embed "handler.go" lines 10-20 as "Request handler"
embed "handler.go:10-20"
embed "handler.go" line 10
```

Line ranges are 1-based and inclusive (supports `lines <start>-<end>`, `line <n>`, interpolated `lines "${span}"`, or `"<path>:<start>-<end>"`). Top-level `embed` statements appear in `## Embedded Reference Files`; block-level `embed` statements emit inline as a numbered step.

### `rule "<text>"`

States an invariant or constraint the agent must obey. Top-level `rule` statements appear in `## Global Rules & Constraints`; block-level `rule` statements render as inline scoped rules.

### `avoid "<constraint>"`

States an explicit negative constraint ("do NOT"). Top-level `avoid` statements appear in a dedicated `## Do Not` section (`<do_not>` in XML); block-level `avoid` statements render inline as `> **Avoid:** ...`:

```python
avoid "Do not change exported function signatures"
```

### `run "<command>"`

Adds a numbered shell command checkpoint (`go test ./...`, `npm test`, etc.) and adds it to the Final Checklist.

### `verify "<check>"`

Adds a verification checkpoint (`- [ ] ...`) at the current step and repeats it in the Final Checklist.

### `note "<text>"`

Adds a concise explanatory callout (`> **Note:** ...`) without incrementing the step number.

## Composition: `import` vs. `add()`

AI-Lang provides two distinct ways to combine `.al` files:

| Feature | `import "<path.al>"` | `add("<path.al>")` |
|---|---|---|
| Allowed in | `type file` and `type run` (top-level only) | `type run` only (top-level or inside `step`/`if`/`for`) |
| Purpose | Share reusable `rule`, `avoid`, `context`, `embed`, `template`, string vars, and `prompt` templates | Embed one or more `type file` specs (supports globs like `add("specs/*.al")` in sorted order) |
| Target file requirement | Imported file usually omits `type`/`name` | Every matched file **must** have `type file "<target>"` |
| Scope | Merges definitions into current file's scope | Compiles target file in isolation and embeds its steps in place |
