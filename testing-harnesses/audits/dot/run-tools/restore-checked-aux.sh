#!/usr/bin/env bash
# Restore an exact archived auxiliary binary from a completed stage.
set -euo pipefail
[[ $# == 2 && "$1" =~ ^ma[0-9]{4}$ && "$2" =~ ^(official-updater|build-amd64|build-arm64|stock|scratch)$ ]]
cd "$(dirname "$0")/.."
stage="$1"; artifact="$2"
test "$(cat "$stage/run.exit")" = 0
case "$artifact" in
    stock|scratch) dst="$stage/bins/$artifact" ;;
    *) dst="$stage/tmp/$artifact" ;;
esac
r="$dst.archive.sha256"
expected="$(awk -v path="$artifact" '$2==path{print $1}' "$r")"
[[ "$expected" =~ ^[a-f0-9]{64}$ ]]
test ! -L "$dst"
if [ -f "$dst" ];then
    test "$(sha256sum "$dst" | cut -d' ' -f1)" = "$expected"
    exit
fi
test -f "$dst.gz" && test ! -L "$dst.gz"
tmp="$(mktemp "$dst.restore.XXXXXX")"
trap 'rm -f -- "$tmp"' EXIT
gzip -dc -- "$dst.gz" >"$tmp"
test "$(sha256sum "$tmp" | cut -d' ' -f1)" = "$expected"
chmod 0755 "$tmp"
ln -- "$tmp" "$dst"
printf 'Restored %s at %s\n' "$dst" "$expected"
