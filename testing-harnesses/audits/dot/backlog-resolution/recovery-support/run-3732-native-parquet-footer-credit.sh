#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3732/out/qualification.exit;then exit 0;fi
test "$(cat studies/3732/out/isolated.exit)" = 0
w=$(mktemp -d "$TMPDIR/pq-credit3732.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/3639/producer.py "$base" >"$w/wide.json" 2>"$w/wide.log";cmp studies/3639/out/producers.json "$w/wide.json"
python studies/3640/producer_medium.py "$base" >"$w/medium.json" 2>"$w/medium.log";cmp studies/3640/out/medium.json "$w/medium.json"
python studies/3640/producer_holdout.py "$base/zs-pq-span3640-holdout" >"$w/holdouts.json";cmp studies/3640/out/holdouts.json "$w/holdouts.json"
python studies/3665/producer_mixed.py "$base" >"$w/mixed.json" 2>"$w/mixed.log";cmp studies/3665/out/mixed.json "$w/mixed.json"
python studies/3731/producer.py "$base" >"$w/wide-mixed.json" 2>"$w/wide-mixed.log";cmp studies/3731/out/producer.json "$w/wide-mixed.json"
python studies/3732/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3732 '^TestBacklogNativeParquetCredit(Control|Store)?3732$' producer_guard235_test.go owner_helpers1467_test.go studies/3732/out
