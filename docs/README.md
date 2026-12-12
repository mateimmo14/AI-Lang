# AI-Lang (`alang`) Documentation

AI-Lang is a lightweight language that fuses **real software engineering structure** (typed targets, explicit context, invariant rules, verbatim code blocks, control flow, and test/verification gates) with **vibe coding** (natural-language `prompt(...)` directives).

Writing an `.al` file and compiling it with `alang <file.al>` produces a deterministic, **top-to-bottom** Markdown instruction sheet (`PROMPT.md` or `<NAME>.md`) designed specifically for AI coding agents.

## Contents

- [Getting Started](getting-started.md) — Install `alang`, run your first compilation (`alang file.al`), and use all CLI commands.
- [Language Reference](language-reference.md) — Syntax, indentation, comments, directives (`name`, `type`), variables, `${var}` interpolation, triple-quoted strings, scoping, and errors/warnings.
- [Built-ins & Blocks](builtins-and-blocks.md) — Reference for `prompt()`, `.proceed()`, `.with()`, `.expect()`, `template`, `code`, `function`, `step`, `if`/`else`, `for`, `context`, `embed`, `rule`, `avoid`, `run`, `verify`, `note`, `import`, and `add()` (including globs).
- [Output Formats (`markdown` / `xml` / `compact`)](output-format.md) — Exact structure of generated execution sheets and format profiles.
- [Examples & Patterns](examples.md) — Annotated walkthroughs from single-file specs to multi-file `type run` orchestration with `add()`.
