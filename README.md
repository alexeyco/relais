# relais

A [Rex](https://www.superlogical.com/rex) plugin that connects Zed's Agent Panel
to the coding agent already running in a Rex terminal via ACP.

## Installation

Relais requires macOS, Git, Rex, and Zed. The review workflow has been tested
with Zed 1.33.0.

Install [Amber](https://github.com/rawnly/amber), then add Relais to your Rex
configuration, usually `~/.config/rex/init.lua`. Use the Amber path printed by
its installer and a published tag from [Releases][releases].

```lua
local amber = dofile(os.getenv("HOME") .. "/.local/share/rex/amber/amber.lua")
local relais_version = "v0.1.1"

amber.setup({
  plugins = {
    {
      "alexeyco/relais",
      main = "relais",
      version = relais_version,
      build = function(ctx)
        return ctx.exec({ "sh", "scripts/download-release.sh", relais_version })
      end,
    },
  },
})
```

If you already use Amber, add the entry to your existing plugin list. Reload the
configuration and install the plugin.

```sh
rex config reload
amber install
```

Amber downloads and verifies the macOS binary for the selected tag. To update,
change `relais_version`, reload the Rex configuration, and run
`amber update alexeyco/relais`.

## Usage

1. In a Rex pane running Codex, Claude Code, OpenCode, or Pi inside a Git
   repository, press `cmd+shift+r` to open a dedicated Zed window. Set
   `opts.key` in the Amber entry to change this shortcut.
2. In Zed, press `cmd+alt+n` to open a Relais thread.
3. Use `cmd+>` to add each code selection to the draft, write your comments, and
   send the draft as one request. You can send follow-up messages in the same
   thread.

Relais delivers each request to the original agent, which can edit project files
and return a textual answer using the bundled `relais reply` command. Zed
displays the answer in the Agent Panel. On macOS, the launcher attempts to put
the review window in fullscreen using Accessibility. If macOS denies access, the
review opens in a regular window and Rex reports which permission to grant to
Rex Server. The review window uses its own copies of the installed extensions
and shares their downloaded language servers.

One review handles one request at a time. If the origin agent is busy, Relais
waits for it to become available. If its foreground process changes, Relais
reports the error in Zed. Closing the last window ends the review.

## Documentation

See the [behavior specifications](docs/spec/index.md) and the
[design note](docs/design.md).

## Development

For a local checkout, set `path = "/absolute/path/to/relais"` in the Amber entry
and remove `version` and `build`. Run `make build` in the checkout with Go 1.24
or newer, then reload the Rex configuration.

Run `make check` to build and verify the project. `make help` lists the targets.
See [CONTRIBUTING.md](CONTRIBUTING.md) for the development and release workflow.

## License

[MIT](LICENSE).

[releases]: https://github.com/alexeyco/relais/releases
