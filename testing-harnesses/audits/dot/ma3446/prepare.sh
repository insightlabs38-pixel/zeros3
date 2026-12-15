#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p ma3446/fixture
while read -r hash file;do
 [[ "$hash" =~ ^[a-f0-9]{64}$ && "$file" =~ ^cmake-(4\.2\.3|4\.3\.5|4\.3\.6)\.tar\.gz$ ]]
 check(){ printf '%s  %s\n' "$hash" "$1" | sha256sum -c - >/dev/null; }
 dst="ma3446/fixture/$file"
 if test -f "$dst"; then check "$dst";continue;fi
 prev="lr735/fixture/$file";if [[ "$file" == cmake-4.2.3.tar.gz ]];then prev="lr752/tmp/$file";fi
 if test -f "$prev";then
   check "$prev";ln "$prev" "$dst" 2>/dev/null || cp "$prev" "$dst"
 else
   ver="${file#cmake-}";ver="${ver%.tar.gz}"
   tmp="$(mktemp "ma3446/fixture/.stage.XXXXXX")"
   trap 'rm -f -- "$tmp"' EXIT
   curl --fail --location --silent --show-error --max-time 100 --retry 2 "https://github.com/Kitware/CMake/releases/download/v$ver/$file" -o "$tmp"
   check "$tmp";mv -- "$tmp" "$dst";trap - EXIT
 fi
 check "$dst"
done <ma3446/SHA256SUMS
