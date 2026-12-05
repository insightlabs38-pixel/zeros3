#!/usr/bin/env bash
# From detached DF38 source, with no audit patches already applied.
set -euo pipefail
unit=$(cd "$(dirname "$0")/.." && pwd)
: "${MA39_FIXTURES:?point this at fixtures from code/run.sh}"
if [[ -n "$(git status --porcelain 2>/dev/null)" ]]; then
  echo 'Select an isolated, clean source worktree' >&2
  exit 2
fi
printf '%s  %s\n' 0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9 zeros3.go | sha256sum -c -
curl -fsSL --max-time 90 https://www.lua.org/ftp/lua-5.4.7.tar.gz -o "$MA39_FIXTURES/lua-next.tar.gz"
printf '%s  %s\n' 9fbf5e28ef86c69858f6d3d34eccc32e911c1a28b4120ff3e84aaa70cfbf1e30 "$MA39_FIXTURES/lua-next.tar.gz" | sha256sum -c -
gzip -dc "$MA39_FIXTURES/lua-next.tar.gz" > "$MA39_FIXTURES/lua-next.tar"
zstd -q -f -T1 -3 --check "$MA39_FIXTURES/lua-next.tar" -o "$MA39_FIXTURES/lua-next.tar.zst"
git apply --check "$unit/patches/combined.patch"
git apply "$unit/patches/combined.patch"
for f in stream ordering signed; do cp "$unit/code/${f}_test.go" "ma39_${f}_test.go"; done
bash "$unit/code/qualify.sh" "${1:?standalone output path}"
