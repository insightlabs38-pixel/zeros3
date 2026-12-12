#!/bin/bash
# stdout: path of one immutable producer updater. Validate from the exact
# baseline and consumer toolchain. Run its normal (non-update) tests on
# the candidate with a fresh build as before.
set -euo pipefail
base="$(cd "${1:?pristine baseline}" && pwd)"
cache="${2:?artifact directory}"
mkdir -p "$cache"
cache="$(cd "$cache" && pwd)"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
key="$({
  go env GOOS GOARCH CGO_ENABLED GOFLAGS GOTOOLCHAIN GOROOT GOVERSION GOEXPERIMENT
  (cd "$base"; sha256sum go.mod zeros3.go *_test.go)
} | sha256sum | cut -d' ' -f1)"
name="$cache/$key"
exec 8>"$cache/launcher.lock"
flock -w 600 8
if [[ ! -x "$name" || ! -f "$name.sha256" ]] || ! (cd "$cache"; sha256sum -c --status "$key.sha256"); then
  tmp="$(mktemp -d "$cache/.build.XXXXXX")"
  trap 'rm -rf -- "$tmp"' EXIT
  (cd "$base"; go test -c -o "$tmp/updater" .) >&2
  chmod 0555 "$tmp/updater"
  hash="$(sha256sum "$tmp/updater" | cut -d' ' -f1)"
  printf '%s  %s\n' "$hash" "$key" > "$tmp/check"
  mv -f "$tmp/updater" "$name"
  mv -f "$tmp/check" "$name.sha256"
  echo 'built pinned producer updater' >&2
else
  echo 'reused verified producer updater' >&2
fi
printf '%s\n' "$name"
