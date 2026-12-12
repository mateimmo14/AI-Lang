# Examples & Patterns

All runnable examples live in [examples/](../examples/).

## 1. Single-File Go Server (`examples/http_server.al`)

Demonstrates `type file`, deferred prompt declaration (`mux = prompt(...)`), `function main:` orientation, and `.proceed("...")` with further algorithm instructions:

```sh
alang examples/http_server.al --stdout
```

Notice how `mux` is declared at the top of the file for readability, yet `Step 1` is emitted inside `### Function: main` right where `mux.proceed()` is called.

## 2. Greenfield Project (`examples/new_project.al`)

Demonstrates `type run` for broad project bootstrapping where functions are omitted:

```sh
alang examples/new_project.al --stdout
```

Because `setup_project` was assigned without `.proceed()`, `alang` emits it in-place as `Step 1` and prints a helpful warning to `stderr` (pass `--strict` if you want un-proceeded prompts to be errors).

## 3. Reusable Named Task (`examples/update_docs.al`)

Demonstrates `name "UPDATE_DOCS"` so compiling writes `UPDATE_DOCS.md` instead of `PROMPT.md`, plus inline `prompt(...).proceed()`:

```sh
alang examples/update_docs.al
```

## 4. Full Fusion Spec (`examples/full_fusion.al` + `examples/shared_rules.al`)

Combines `import`, `context`, `rule`, `${var}` interpolation, verbatim `code "go":`, `function`, `step`, `if`/`else`, `for`, `run`, `verify`, `note`, `.with()`, and `.expect()` in one cohesive spec:

```sh
alang examples/full_fusion.al --stdout
```

## 5. Multi-File Orchestration (`examples/build_app.al`)

Uses `type run` together with `add("http_server.al")` and `add("update_docs.al")` to compile multiple file-level `.al` specs into a single top-to-bottom execution sheet:

```sh
alang examples/build_app.al --stdout
```

## 6. Globbed Modular Specs, Templates, Embed & Avoid (`examples/glob_project.al`)

Demonstrates `add("specs/*.al")` expanding [examples/specs/users_api.al](../examples/specs/users_api.al) (`type new file`, `embed "schema.sql"`, `avoid`, `template endpoint(...)`) and [examples/specs/auth_api.al](../examples/specs/auth_api.al) (`type edit file`, `avoid`) in sorted order:

```sh
alang examples/glob_project.al --stdout
alang examples/glob_project.al --stdout --format xml
alang examples/glob_project.al --stdout --format compact
```

## 7. Parameterized Builds (`examples/release_service.al`)

Demonstrates required `param service` and optional `param port = "8080"` overridden via `--var`:

```sh
alang examples/release_service.al --var service=billing --stdout
alang copy examples/release_service.al --var service=billing --var port=9000
alang stats examples/release_service.al --var service=billing
```
