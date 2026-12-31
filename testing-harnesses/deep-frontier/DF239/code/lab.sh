#!/bin/sh
# lab.sh REPO BASE OURS THEIRS DATA: three revisions of a repository (the engine, docs, scripts, deep-frontier reports) as
# directories, every time set to one instant.
set -e
repo=$1; data=$5
for k in base:$2 ours:$3 theirs:$4; do
  name=${k%%:*}; rev=${k#*:}
  rm -rf "$data/$name"; mkdir -p "$data/$name"
  git -C "$repo" archive "$rev" -- zeros3.go docs scripts testing-harnesses/deep-frontier "*.md" | tar -x -C "$data/$name"
  find "$data/$name" -exec touch -h -d 2026-01-01T00:00:00Z {} +
done
