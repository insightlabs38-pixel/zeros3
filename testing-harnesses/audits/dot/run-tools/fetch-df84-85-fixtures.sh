#!/bin/bash
set -euo pipefail
scriptdir="$(cd "$(dirname "$0")" && pwd)"
dest="${1:?destination is required, typically lr621/corpus}"
mkdir -p -- "$dest"
test -d "$dest" && test ! -L "$dest"
manifest="$scriptdir/df84-85-fixtures.sha256"
tmp="$(mktemp -d "$dest/.fixture-fetch.XXXXXX")"; trap 'rm -rf -- "$tmp"' EXIT
while read -r hash name; do
    [[ "$hash" =~ ^[a-f0-9]{64}$ ]] || exit 3
    case "$name" in
        nginx-1.28.3.tar.gz) url=https://nginx.org/download/nginx-1.28.3.tar.gz ;;
        zstd-1.5.7.tar.gz) url=https://github.com/facebook/zstd/releases/download/v1.5.7/zstd-1.5.7.tar.gz ;;
        *) exit 3 ;;
    esac
    test ! -L "$dest/$name"
    if [ -e "$dest/$name" ]; then
        printf '%s  %s\n' "$hash" "$dest/$name" | sha256sum -c --status -
        continue
    fi
    curl -fLsS --connect-timeout 12 --max-time 65 --retry 1 -o "$tmp/$name" "$url"
    printf '%s  %s\n' "$hash" "$tmp/$name" | sha256sum -c --status -
    ln -- "$tmp/$name" "$dest/$name"
done <"$manifest"
if [ -e "$dest/checks-2328.sha256" ]; then
    test ! -L "$dest/checks-2328.sha256" && cmp -s "$manifest" "$dest/checks-2328.sha256"
else
    test ! -L "$dest/checks-2328.sha256"
    cp "$manifest" "$tmp/checks-2328.sha256"
    ln -- "$tmp/checks-2328.sha256" "$dest/checks-2328.sha256"
fi
(cd "$dest" && sha256sum -c checks-2328.sha256)
