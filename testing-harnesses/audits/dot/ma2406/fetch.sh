#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
archive=curl-8.24.0.tar.gz
dest=lr621/corpus
mkdir -p "$dest"
test -d "$dest" && test ! -L "$dest" && test ! -L "$dest/$archive"
if [ ! -e "$dest/$archive" ]; then
    tmp="$(mktemp -d "$dest/.curl-source.XXXXXX")"; trap 'rm -rf -- "$tmp"' EXIT
    curl -fLsS --connect-timeout 12 --max-time 65 --retry 1 -o "$tmp/$archive" "https://curl.se/download/$archive"
    (cd "$tmp";sha256sum -c "$OLDPWD/ma2406/curl-release.sha256")
    ln -- "$tmp/$archive" "$dest/$archive"
fi
(cd "$dest";sha256sum -c ../../ma2406/curl-release.sha256)
