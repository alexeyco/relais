# AGENTS.md

Relais is a Go and Lua plugin for Rex. See [README.md](README.md) for usage,
[specifications](docs/spec/index.md) for behavior,
[the design note](docs/design.md) for the transport, and
[CONTRIBUTING.md](CONTRIBUTING.md) for contributor conventions.

## Working in this repository

- Write code, comments, and repository documentation in English.
- Keep domain rules in `internal/domain`, use cases and ports in
  `internal/application`, and each adapter in `internal/adapters/<adapter>/`.
- Use external Go test packages ending in `_test`. Generate mocks with
  `go tool mockgen` into the declaring package's `mocks/<source>.go`, named
  after the file declaring the interfaces. Reuse the generated mocks across test
  packages.
- Separate logical blocks of Go code with blank lines and follow
  `.golangci.yml`.
- Target Lua 5.1 for the Rex action. Consult the Rex documentation for its API.
- Address the origin terminal by explicit session and block IDs. Check its
  foreground process before delivery.
- Keep each review's ACP process, profile, and request files private to its
  lifetime.
- Pass external commands as argument arrays. Keep user code and agent responses
  out of diagnostic logs.
- Keep the release asset names in the workflow and Amber installer in sync.

## Checks

Run `make check` before reporting a change as verified. It builds the Go binary,
checks the Go and Lua code, and verifies Markdown formatting.

## Git boundaries

Stage, commit, push, tag, or open a pull request only when the user explicitly
authorizes that action.
