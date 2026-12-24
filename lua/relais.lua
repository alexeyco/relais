local AGENTS = { codex = true, claude = true, opencode = true, pi = true }
local source = debug.getinfo(1, "S").source:gsub("^@", "")
local directory = source:match("(.*/)") or "./"
local M = {}

local function terminal_method(ctx, method)
  return rex.call("block.method", {
    session_id = ctx.session_id,
    block_id = ctx.block_id,
    method = method,
    args = {},
  })
end

local function detect_agent(ctx, foreground)
  local status = terminal_method(ctx, "program_status")
  for _, record in ipairs(status and status.records or {}) do
    if AGENTS[record.app] then
      return record.app
    end
  end
  if AGENTS[foreground.name] then
    return foreground.name
  end
end

local function wait_for_launch(handle, read_output)
  -- Rex delivers output during wait. Stop at the first complete line,
  -- without waiting for the review window to close.
  for _ = 1, 150 do
    local result = handle:wait(0.1)
    if result then
      if not result.ok then
        error("Relais could not start: " .. (result.stderr or ""), 0)
      end
      return
    end
    local status = read_output():match("^([^\n]+)\n")
    if status == "ready" then
      return
    end
    if status then
      error("Relais opened in a regular window. " .. status, 0)
    end
  end
end

function M.setup(opts)
  opts = opts or {}
  local binary = opts.binary or directory .. "../bin/relais"
  local reviews = {}

  rex.action({
    name = "relais",
    title = "Relais: review in Zed",
    run = function(ctx)
      if not ctx or not ctx.session_id or not ctx.block_id then
        error("Relais requires a focused agent terminal", 0)
      end

      local existing = reviews[ctx.block_id]
      if existing and existing:running() then
        error("Relais is already open for this terminal", 0)
      end

      local process = terminal_method(ctx, "process")
      local foreground = process and process.foreground
      if not foreground or not foreground.cwd or not foreground.pid then
        error("Could not read the focused terminal process", 0)
      end
      local agent = detect_agent(ctx, foreground)
      if not agent then
        error("No supported agent in this terminal", 0)
      end

      local git = rex.exec({ "git", "rev-parse", "--show-toplevel" }, {
        cwd = foreground.cwd,
        timeout = 5,
      })
      if not git or not git.ok then
        error("Relais requires a Git repository", 0)
      end
      local root = git.stdout:gsub("[\r\n]+$", "")

      local output = ""
      local handle, err = rex.exec.start({
        binary, "review",
        "--session", ctx.session_id,
        "--block", ctx.block_id,
        "--agent", agent,
        "--pid", tostring(foreground.pid),
        "--project", root,
      }, {
        cwd = root,
        detach = true,
        stdout = function(chunk)
          output = output .. chunk
        end,
      })
      if not handle then
        error("Could not launch Relais: " .. tostring(err), 0)
      end

      reviews[ctx.block_id] = handle
      wait_for_launch(handle, function() return output end)
    end,
  })
  rex.bind(opts.key or "cmd+shift+r", "relais")
end

return M
