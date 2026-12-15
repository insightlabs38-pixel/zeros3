#!/bin/bash
# Only the exact already selected DF103 audit compiler; never overwrite another installation.
set -euo pipefail
cd "$(dirname "$0")/.."
parent="$(dirname "$PWD")"
test "$(uname -sm)" = 'Linux x86_64' || { echo 'DF103 compiler pin is Linux amd64' >&2; exit 2; }
dest="$parent/toolchain"
[[ ! -L "$dest" && ! -L "$parent/cache" ]] || { echo 'Unexpected symlink at compiler or cache directory' >&2; exit 2; }
mkdir -p "$dest" "$parent/cache"
exec 6>"$dest/.df103-bootstrap.lock"
flock -w 180 6
pin='go version go1.27.0 linux/amd64'
verify() { [[ -x "$1/bin/go" && "$(env GOTOOLCHAIN=local "$1/bin/go" version)" = "$pin" ]]; }
if [[ -e "$dest/go" || -L "$dest/go" ]];then
    verify "$dest/go" || { echo 'Existing Go installation is not the exact DF103 version; left unchanged' >&2; exit 3; }
    echo "Verified existing $pin"
    exit 0
fi
archive='go1.27.0.linux-amd64.tar.gz'
sha='675c26c449cbb18fc24b74650de1eabbae6e16f64326fd85a283fb3b58280685'
tmp="$(mktemp -d "$dest/.df103.XXXXXX")"
trap 'rm -rf -- "$tmp"' EXIT
curl -fsSL --proto '=https' --proto-redir '=https' --connect-timeout 15 --max-time 150 --retry 2 "https://go.dev/dl/$archive" -o "$tmp/$archive"
printf '%s  %s\n' "$sha" "$tmp/$archive" | sha256sum -c --status
tar -xzf "$tmp/$archive" -C "$tmp"
verify "$tmp/go"
mv -T -- "$tmp/go" "$dest/go"
echo "Restored verified $pin"
