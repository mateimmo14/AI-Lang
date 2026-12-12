if vim.b.did_ftplugin then
  return
end
vim.b.did_ftplugin = true

vim.bo.commentstring = "# %s"
vim.bo.expandtab = true
vim.bo.shiftwidth = 4
vim.bo.tabstop = 4
vim.bo.softtabstop = 4

local bufnr = vim.api.nvim_get_current_buf()
local alang = require("alang")

vim.api.nvim_buf_create_user_command(bufnr, "AlangBuild", function(opts)
  alang.build({ format = opts.args ~= "" and opts.args or nil })
end, {
  nargs = "?",
  desc = "Compile current .al file with alang",
  complete = function()
    return { "markdown", "xml", "compact" }
  end,
})

vim.api.nvim_buf_create_user_command(bufnr, "AlangCheck", function()
  alang.check()
end, {
  desc = "Check current .al file with alang check",
})

vim.api.nvim_buf_create_user_command(bufnr, "AlangPreview", function(opts)
  alang.preview({ format = opts.args ~= "" and opts.args or nil })
end, {
  nargs = "?",
  desc = "Preview compiled output of current .al file in a split",
  complete = function()
    return { "markdown", "xml", "compact" }
  end,
})
