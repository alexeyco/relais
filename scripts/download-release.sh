#!/bin/sh
set -eu

fail() {
  printf 'relais: %s\n' "$*" >&2
  exit 1
}

tag=${1:-}
case "$tag" in
  *[!a-zA-Z0-9.+-]*) fail "invalid release tag: $tag" ;;
  v[0-9]*) ;;
  *) fail "pass the configured release tag as the first argument" ;;
esac

commit=$(git rev-parse --verify "refs/tags/$tag^{commit}" 2>/dev/null) \
  || fail "release tag is missing from the checkout: $tag"
head=$(git rev-parse --verify HEAD) || fail "could not read the checked-out revision"
[ "$head" = "$commit" ] || fail "checkout must be at $tag"

[ "$(uname -s)" = Darwin ] || fail "release binaries require macOS"
machine=$(uname -m)
case "$machine" in
  arm64) arch=arm64 ;;
  x86_64) arch=amd64 ;;
  *) fail "unsupported architecture: $machine" ;;
esac

name="relais-${tag#v}-darwin-${arch}.tar.gz"
url="https://github.com/alexeyco/relais/releases/download/$tag/$name"

mkdir -p bin
tmp=$(mktemp -d bin/.release.XXXXXX) || fail "could not create a temporary directory"
trap 'rm -rf "$tmp"' 0
trap 'exit 1' HUP INT TERM

curl -fsSL "$url" -o "$tmp/$name" || fail "could not download $name"
curl -fsSL "$url.sha256" -o "$tmp/$name.sha256" \
  || fail "could not download checksum for $name"

expected=$(awk 'NR == 1 { print $1 }' "$tmp/$name.sha256")
case "$expected" in
  *[!0-9a-f]*|'') fail "invalid checksum for $name" ;;
esac
[ "${#expected}" -eq 64 ] || fail "invalid checksum for $name"
actual=$(shasum -a 256 "$tmp/$name") || fail "could not hash $name"
[ "$expected" = "${actual%% *}" ] || fail "checksum mismatch for $name"

tar -xzf "$tmp/$name" -C "$tmp" relais || fail "could not extract $name"
[ -f "$tmp/relais" ] && [ ! -L "$tmp/relais" ] || fail "archive has no regular binary"
chmod 0755 "$tmp/relais"
mv -f "$tmp/relais" bin/relais
