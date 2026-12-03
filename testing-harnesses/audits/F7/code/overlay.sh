#!/bin/sh
# Usage: overlay.sh <detached-worktree-of-audited-source> [test-binary-out]
# Copies the F7 test overlays (code/zeros3_f7_*_test.go) into the worktree root and builds one test binary.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
wt=$1
out=${2:-$wt/f7.test}
cp "$here"/zeros3_f7_*_test.go "$wt"/
cd "$wt" && go test -c -o "$out" .
echo "built $out at $(git -C "$wt" rev-parse HEAD)"
