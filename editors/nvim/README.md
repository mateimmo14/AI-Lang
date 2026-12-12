# `alang.nvim` — AI-Lang Plugin for Neovim

Provides filetype detection, syntax highlighting (including embedded `code "<lang>":` blocks), Python-style indentation, and `:AlangBuild`, `:AlangCheck`, and `:AlangPreview` commands for `.al` files.

## Installation (`lazy.nvim` / LazyVim)

```lua
{
  dir = "/path/to/AI-Lang/editors/nvim",
  name = "alang.nvim",
  ft = "al",
  init = function()
    vim.filetype.add({
      extension = {
        al = "al",
      },
    })
  end,
  opts = {
    bin = "alang",
    default_format = "markdown", -- "markdown", "xml", or "compact"
  },
}
```

## Buffer Commands

- `:AlangCheck` — runs `alang check` on the current file and populates the quickfix list on errors/warnings.
- `:AlangBuild [markdown|xml|compact]` — compiles the current `.al` file.
- `:AlangPreview [markdown|xml|compact]` — compiles to stdout and opens a read-only preview split.
