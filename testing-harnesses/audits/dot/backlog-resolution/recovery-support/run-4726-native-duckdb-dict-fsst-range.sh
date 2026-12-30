#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4726/out/qualification.exit || exit 0
test "$(cat studies/4726/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/duckdb4726.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4717_ROOT="$w/input" ZS4724_ROOT="$w/forced"
python studies/4717/restore.py "$ZS4717_ROOT";python studies/4724/restore.py "$ZS4724_ROOT"
python studies/4716/acquire.py "$base/zs-duckdb4716" >"$w/acquire.json";cmp studies/4716/out/acquire.json "$w/acquire.json"
PYTHONPATH="$base/zs-duckdb4716/lib" python studies/4725/reference.py "$ZS4717_ROOT" "$ZS4724_ROOT" >"$w/reference.json";cmp studies/4725/out/reference.json "$w/reference.json"
python studies/4726/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4726 '^TestDuckDBDictFSST4726$' producer_guard235_test.go owner_helpers1467_test.go studies/4726/out
