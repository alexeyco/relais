# Installation

## Purpose

Install the Relais binary that matches the plugin checkout and the user's Mac.

## Global Constraints

- Published binaries target macOS `arm64` and `amd64`.
- GitHub release builds start on a pushed tag matching `v*`.
- Amber installation requires a checkout at a published version tag such as
  `v0.1.0`.
- The binary used by the plugin is `bin/relais` unless `opts.binary` specifies
  another path.

## Requirements

### Publish assets for both Mac architectures

The release workflow SHALL publish both macOS binaries with SHA-256 checksums
after validation and both builds succeed.

#### Successful tagged build

- **WHEN** validation and both builds pass for tag `v0.1.0`
- **THEN** the release contains `relais-0.1.0-darwin-arm64.tar.gz` and
  `relais-0.1.0-darwin-amd64.tar.gz`
- **AND** each archive contains an executable named `relais` and has a matching
  `.sha256` asset

#### Failed tagged build

- **WHEN** validation or either build fails
- **THEN** the workflow stops before publication

### Install a verified executable

The Amber build step SHALL use the configured tag and verify the archive's
SHA-256 checksum before replacing `bin/relais`.

#### Install a pinned release

- **WHEN** Amber installs a valid published tag on a supported Mac
- **THEN** the build step downloads the archive for the checked-out tag and Mac
  architecture and installs its executable at `bin/relais`

#### Install a commit with two release tags

- **WHEN** the checked-out commit has two tags and Amber selects one of them
- **THEN** the build step downloads the archive for the selected tag

#### Reject an invalid archive

- **WHEN** the archive or checksum is unavailable, or the digest does not match
- **THEN** the build step reports an error and preserves any existing executable
