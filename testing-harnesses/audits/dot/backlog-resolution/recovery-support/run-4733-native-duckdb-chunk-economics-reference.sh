#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4733/out/qualification.exit || exit 0
w=$(mktemp -d "$TMPDIR/duckdb4733.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4717_ROOT="$w/input";python studies/4717/restore.py "$ZS4717_ROOT"
python studies/4731/reference.py "$ZS4717_ROOT" >"$w/reference.json";cmp studies/4731/out/reference.json "$w/reference.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4733 '^TestDuckDBPhysicalChunkEconomics4733$' owner_helpers1467_test.go studies/4733/out
