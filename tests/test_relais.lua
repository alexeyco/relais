local action, key, launch, chunks
local calls = {}
local handle = {
  running = function() return true end,
  wait = function()
    assert(#chunks > 0, "action waited past the launch result")
    launch.stdout(table.remove(chunks, 1))
    return nil, "timeout"
  end,
}

rex = {
  action = function(value) action = value end,
  bind = function(value, name)
    key = value
    assert(name == "relais")
  end,
  call = function(method, args)
    assert(method == "block.method")
    assert(args.session_id == "session:origin")
    assert(args.block_id == "block:origin")
    calls[#calls + 1] = args.method
    if args.method == "process" then
      return { foreground = { pid = 123, name = "node", cwd = "/project/subdir" } }
    end
    return { records = { { app = "codex" } } }
  end,
  exec = function(argv, opts)
    assert(argv[1] == "git" and opts.cwd == "/project/subdir")
    return { ok = true, stdout = "/project\n" }
  end,
}
setmetatable(rex, { __index = function() error("unknown Rex function") end })
-- Rex exposes exec as both a callable value and a table with start.
local exec = rex.exec
rex.exec = setmetatable({
  start = function(argv, opts)
    launch = argv
    launch.stdout = opts.stdout
    assert(opts.cwd == "/project" and opts.detach)
    return handle
  end,
}, { __call = function(_, ...) return exec(...) end })

local plugin = dofile("lua/relais.lua")
plugin.setup({ binary = "/bin/relais" })
assert(key == "cmd+shift+r")
local ctx = { session_id = "session:origin", block_id = "block:origin" }
chunks = { "rea", "dy\n" }
action.run(ctx)
assert(table.concat(calls, ",") == "process,program_status")
assert(table.concat(launch, "|") ==
  "/bin/relais|review|--session|session:origin|--block|block:origin|--agent|codex|--pid|123|--project|/project")
local ok, err = pcall(action.run, ctx)
assert(not ok and tostring(err):find("already open", 1, true))
plugin.setup({ binary = "/bin/relais" })
chunks = { "Allow Rex Server in Accessibility.\n" }
ok, err = pcall(action.run, ctx)
assert(not ok and tostring(err):find("Allow Rex Server in Accessibility.", 1, true))
ok, err = pcall(action.run, ctx)
assert(not ok and tostring(err):find("already open", 1, true))
print("Relais Lua tests passed")
