#!/bin/bash
# Restore a losslessly packed, completed local Linux artifact. Never rebuild it.
set -euo pipefail
[[ $# == 2 && "$1" =~ ^ma[0-9]{4}$ && "$2" =~ ^(amd64|arm64)$ ]]
cd "$(dirname "$0")/.."
stage="$1"; arch="$2"
test "$(cat "$stage/run.exit")" = 0
dst="$stage/tmp/build-$arch"
receipt="$stage/raw/build-patches.sha256"
expected="$(awk -v path="../tmp/build-$arch" '$2==path{print $1}' "$receipt")"
[[ "$expected" =~ ^[a-f0-9]{64}$ ]]
if [ -e "$dst" ]; then
  test "$(sha256sum "$dst" | cut -d' ' -f1)" = "$expected"
  exit
fi
test ! -L "$dst"
test -f "$dst.gz" && test ! -L "$dst.gz"
tmp="$(mktemp "$dst.restore.XXXXXX")"
trap 'rm -f -- "$tmp"' EXIT
gzip -dc -- "$dst.gz" > "$tmp"
test "$(sha256sum "$tmp" | cut -d' ' -f1)" = "$expected"
chmod 0755 "$tmp"
ln -- "$tmp" "$dst"
test "$(sha256sum "$dst" | cut -d' ' -f1)" = "$expected"
printf 'Restored %s at %s\n' "$dst" "$expected"
