#!/usr/bin/env bash
# F14: does each audit patch apply, is it already in, or does it conflict, at each pinned worktree?
# Usage: AUDITS=<audit branch>/testing-harnesses/audits apply_matrix.sh <worktree>...
A=${AUDITS:?path to testing-harnesses/audits}
for p in "$A"/F7/patches/*.patch "$A"/F8/patches/*.patch "$A"/F10/patches/*.patch "$A"/F11/patches/*.patch "$A"/F12/patches/*.patch "$A"/F14/patches/*.patch; do
  line="${p#$A/}"
  for wt in "$@"; do
    if git -C "$wt" apply --check "$p" 2>/dev/null; then r=applies
    elif git -C "$wt" apply --check -R "$p" 2>/dev/null; then r=already-in
    else r=conflicts; fi
    line="$line $(git -C "$wt" rev-parse --short HEAD)=$r"
  done
  echo "$line"
done
