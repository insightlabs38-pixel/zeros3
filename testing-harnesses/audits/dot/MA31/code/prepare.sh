#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1")
pin=${2:?tested Git SHA}
out=${3:-fixtures}
mkdir -p "$out"
git -C "$repo" archive "$pin" -- zeros3.go go.mod README.md | zstd -q -3 -f -o "$out/source.zst"
git -C "$repo" show "$pin:zeros3.go" | zstd -q -1 -f -o "$out/engine.zst"
git -C "$repo" ls-tree -r -z --full-tree "$pin" > "$out/tree.z"
cp "$(command -v git)" "$out/git.elf"
cp "$(command -v zstd)" "$out/zstd.elf"
(cd "$out"; zstd --version; git --version; sha256sum *) > raw/fixtures.log
