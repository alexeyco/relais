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
        stdout = false,
      })
      if not handle then
        error("Could not launch Relais: " .. tostring(err), 0)
      end

      local result = handle:wait(0.3)
      if result and not result.ok then
        error("Relais could not start: " .. (result.stderr or ""), 0)
      end
      reviews[ctx.block_id] = handle
    end,
  })
  rex.bind(opts.key or "cmd+shift+r", "relais")
end

return M
