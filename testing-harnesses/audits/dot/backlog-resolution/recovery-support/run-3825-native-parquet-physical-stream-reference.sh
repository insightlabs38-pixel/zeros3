#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3825/out/qualification.exit;then exit 0;fi
test "$(cat studies/3791/out/qualification.exit)" = 0
test "$(cat studies/3732/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/pq3791.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3732/out/candidate.patch)
blob=$(cat studies/3732/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
if ! test -f "$base/zs-pq-wide-mixed3731/cols256-rg8-mixed.parquet";then
 PYTHONPATH="$base/zs-array2093-vendor" python studies/3731/producer.py "$base" >"$w/producer.json";cmp studies/3731/out/producer.json "$w/producer.json"
fi
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3825 '^TestBacklogNativeParquetPhysicalStream3825$' owner_helpers1467_test.go studies/3825/out
