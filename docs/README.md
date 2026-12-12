# AI-Lang (`alang`) Documentation

AI-Lang is a lightweight language that fuses **real software engineering structure** (typed targets, explicit context, invariant rules, verbatim code blocks, control flow, and test/verification gates) with **vibe coding** (natural-language `prompt(...)` directives).

Writing an `.al` file and compiling it with `alang <file.al>` produces a deterministic, **top-to-bottom** Markdown instruction sheet (`PROMPT.md` or `<NAME>.md`) designed specifically for AI coding agents.

## Contents

- [Getting Started](getting-started.md) — Install `alang`, run your first compilation (`alang file.al`), and use all CLI commands.
- [Language Reference](language-reference.md) — Syntax, indentation, comments, directives (`name`, `type`), variables, `${var}` interpolation, triple-quoted strings, scoping, and errors/warnings.
- [Built-ins & Blocks](builtins-and-blocks.md) — Reference for `prompt()`, `.proceed()`, `.with()`, `.expect()`, `code`, `function`, `step`, `if`/`else`, `for`, `context`, `rule`, `run`, `verify`, `note`, `import`, and `add()`.
- [Output Format (`PROMPT.md`)](output-format.md) — Exact structure of the compiled Markdown execution sheet and why it is ordered top-to-bottom.
- [Examples & Patterns](examples.md) — Annotated walkthroughs from single-file specs to multi-file `type run` orchestration with `add()`.
