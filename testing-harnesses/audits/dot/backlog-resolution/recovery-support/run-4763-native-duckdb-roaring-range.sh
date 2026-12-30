#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off PYTHONPATH="$base/zs-duckdb4716/lib"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4763/out/qualification.exit || exit 0
test "$(cat studies/4763/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/duckdb4763.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4761_ROOT="$w/roaring" ZS4758_ROOT="$w/constants"
python studies/4752/restore.py "$ZS4761_ROOT" 4761;python studies/4752/restore.py "$ZS4758_ROOT" 4758
python studies/4762/reference.py "$ZS4761_ROOT" 4761 > "$w/reference.json";cmp studies/4762/out/reference.json "$w/reference.json"
python studies/4762/reference.py "$ZS4758_ROOT" 4758 > "$w/constant.json";cmp studies/4762/out/constant.json "$w/constant.json"
python studies/4763/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4763 '^TestDuckDBRoaringRange4763$' producer_guard235_test.go owner_helpers1467_test.go studies/4763/out
