local M = {}

M.config = {
  bin = "alang",
  default_format = "markdown",
}

function M.setup(opts)
  M.config = vim.tbl_deep_extend("force", M.config, opts or {})
end

local function parse_diagnostics(lines)
  local items = {}
  for _, line in ipairs(lines) do
    local file, lnum, col, sev, msg = line:match("^(.+):(%d+):(%d+): (%a+): (.+)$")
    if file then
      table.insert(items, {
        filename = file,
        lnum = tonumber(lnum),
        col = tonumber(col),
        type = sev == "warning" and "W" or "E",
        text = msg,
      })
    elseif line ~= "" then
      table.insert(items, { text = line, type = "E" })
    end
  end
  return items
end

local function set_quickfix(lines, title, open_on_err, has_err)
  local items = parse_diagnostics(lines)
  vim.fn.setqflist({}, " ", { title = title, items = items })
  if has_err and open_on_err and #items > 0 then
    vim.cmd("copen")
  elseif not has_err and #items == 0 then
    vim.cmd("cclose")
  end
end

local function current_file()
  local path = vim.api.nvim_buf_get_name(0)
  if path == "" then
    vim.notify("alang: save the buffer to a .al file first", vim.log.levels.WARN)
    return nil
  end
  if vim.bo.modified then
    vim.cmd("silent write")
  end
  return path
end

function M.check()
  local path = current_file()
  if not path then
    return
  end
  local cmd = { M.config.bin, "check", path }
  local out = vim.fn.systemlist(cmd)
  local code = vim.v.shell_error
  if code == 0 then
    set_quickfix({}, "alang check", false, false)
    vim.notify(table.concat(out, "\n"), vim.log.levels.INFO)
  else
    set_quickfix(out, "alang check", true, true)
    vim.notify("alang check failed", vim.log.levels.ERROR)
  end
end

function M.build(opts)
  opts = opts or {}
  local path = current_file()
  if not path then
    return
  end
  local fmt = opts.format or M.config.default_format
  local cmd = { M.config.bin, path, "--format", fmt }
  local out = vim.fn.systemlist(cmd)
  local code = vim.v.shell_error
  if code == 0 then
    set_quickfix({}, "alang build", false, false)
    vim.notify(table.concat(out, "\n"), vim.log.levels.INFO)
  else
    set_quickfix(out, "alang build", true, true)
    vim.notify("alang build failed", vim.log.levels.ERROR)
  end
end

function M.preview(opts)
  opts = opts or {}
  local path = current_file()
  if not path then
    return
  end
  local fmt = opts.format or M.config.default_format
  local cmd = { M.config.bin, path, "--stdout", "--format", fmt }
  local out = vim.fn.systemlist(cmd)
  local code = vim.v.shell_error
  if code ~= 0 then
    set_quickfix(out, "alang preview", true, true)
    vim.notify("alang preview failed", vim.log.levels.ERROR)
    return
  end

  set_quickfix({}, "alang preview", false, false)
  vim.cmd("vnew")
  local preview_buf = vim.api.nvim_get_current_buf()
  vim.bo[preview_buf].buftype = "nofile"
  vim.bo[preview_buf].bufhidden = "wipe"
  vim.bo[preview_buf].swapfile = false
  vim.bo[preview_buf].filetype = fmt == "xml" and "xml" or "markdown"
  vim.api.nvim_buf_set_lines(preview_buf, 0, -1, false, out)
  vim.bo[preview_buf].modifiable = false
end

return M
