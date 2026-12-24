# Contributing

## Proposing a change

Keep each pull request focused on one change. Describe the purpose and the
user-visible behavior, and report the checks you ran using the pull request
template. Update the README and design note when the workflow changes. See the
[Code of Conduct](CODE_OF_CONDUCT.md) and use the
[security reporting instructions](SECURITY.md) for vulnerabilities.

## Branch naming

Use `type/<kebab-desc>`, with a type of `feat`, `fix`, `docs`, `refactor`,
`test`, or `chore`.

## Commit messages

Write the subject as an English sentence in the first person and past tense,
such as `Added the review launcher`. Keep it under 72 characters, omit the
terminal period, and write no body. Use the same style for pull request titles.

## Validation

Run `make check` before opening a pull request. CI runs the same target. Use
`make format` to format Go and Markdown. Report which workflows were also
verified in a live Rex and Zed session.

## Setup

Install Go 1.24 or newer, GolangCI-Lint 2.16.0, Lua 5.1, and Prettier 3.x. Run
`make generate` after changing a mocked interface. A live review requires the
macOS tools listed in the README.

## Releases

Pushing a version tag such as `v0.1.0` triggers the release workflow. It runs
the checks on macOS and publishes archives for Apple Silicon and Intel Macs with
their SHA-256 checksums. For `v0.1.0`, the archive names are
`relais-0.1.0-darwin-arm64.tar.gz` and `relais-0.1.0-darwin-amd64.tar.gz`. Amber
passes the configured tag to `scripts/download-release.sh` from the checkout.
The installer verifies that the tag matches `HEAD` before downloading and
installing the corresponding binary into `bin/relais`.
