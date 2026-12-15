#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p ma3434/fixture
while read -r hash file;do
 [[ "$hash" =~ ^[a-f0-9]{64}$ && "$file" =~ ^curl-8\.(19|20|21|22|23|24)\.0\.tar\.gz$ ]]
 check(){ printf '%s  %s\n' "$hash" "$1" | sha256sum -c - >/dev/null; }
 dst="ma3434/fixture/$file"
 if test -f "$dst"; then check "$dst"; continue; fi
 prev="lr737/fixture/$file"
 if test -f "$prev"; then
   check "$prev"
   ln "$prev" "$dst" 2>/dev/null || cp "$prev" "$dst"
 else
   tmp="$(mktemp "ma3434/fixture/.stage.XXXXXX")"
   trap 'rm -f -- "$tmp"' EXIT
   curl --fail --location --silent --show-error --max-time 70 --retry 2 "https://curl.se/download/$file" -o "$tmp"
   check "$tmp"
   mv -- "$tmp" "$dst"
   trap - EXIT
 fi
 check "$dst"
done <ma3434/SHA256SUMS
