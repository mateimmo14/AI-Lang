# Getting Started

## Prerequisites

- Go 1.24 or newer (AI-Lang uses the Go standard library only, with zero external dependencies).

## Installation

Install directly with Go (no clone required):

```sh
go install github.com/mateimmo14/AI-Lang/cmd/alang@latest
```

Or build from a local clone:

```sh
# Install into $GOPATH/bin (or $GOBIN)
go install ./cmd/alang

# Or build a local binary
go build -o alang ./cmd/alang
```

Verify the installation:

```sh
alang version
```

## Quick Start

Compile an `.al` file directly with `alang <file.al>`:

```sh
alang examples/http_server.al
```

By default, this writes `PROMPT.md` in the current working directory (or `<NAME>.md` if the `.al` file specifies `name "<NAME>"`).

## CLI Commands & Flags

### Compile (`alang <file.al>` or `alang build <file.al>`)

```sh
alang file.al                  # Writes PROMPT.md (or <name>.md)
alang file.al -f xml           # Writes PROMPT.xml (or <name>.xml)
alang file.al --format compact # Writes compact token-efficient output
alang file.al -o custom.md     # Writes to exact path custom.md
alang file.al -o build/        # Writes build/PROMPT.md (or build/<name>.md)
alang file.al --out-dir build  # Writes build/PROMPT.md (or build/<name>.md)
alang file.al --stdout         # Prints generated output to stdout without writing a file
alang file.al --strict         # Fails with exit code 1 if any warnings occur
```

Flags may appear either before or after `<file.al>`.

## Editor Support

- **Neovim (`editors/nvim/`)**: Full syntax highlighting (including embedded `code "<lang>":` blocks), indentation, and `:AlangBuild` / `:AlangCheck` / `:AlangPreview` commands. See [editors/nvim/README.md](../editors/nvim/README.md).
- **VS Code (`editors/vscode/`)**: TextMate grammar and language configuration. See [editors/vscode/README.md](../editors/vscode/README.md).

## Manual Page (`man alang`)

Install the `alang(1)` Unix manual page into your user manpath:

```sh
mkdir -p ~/.local/share/man/man1
ln -sf "$(pwd)/man/man1/alang.1" ~/.local/share/man/man1/alang.1
man alang
```

### Validate (`alang check <file.al>`)

Checks syntax, imports, `add()` targets, and semantic rules without writing an output file:

```sh
alang check examples/full_fusion.al
alang check examples/new_project.al --strict
```

### Scaffold (`alang init [file.al]`)

Creates a starter `.al` file (defaults to `prompt.al`):

```sh
alang init main.al --type file --target main.go
alang init plan.al --type run --name BUILD_PLAN
```

Options:
- `--type <file|run>` — Target mode (default `file`)
- `--target <path>` — Target file path when `--type=file` (default `main.go`)
- `--name <NAME>` — Optional `name` directive
- `--force` — Overwrite an existing file
