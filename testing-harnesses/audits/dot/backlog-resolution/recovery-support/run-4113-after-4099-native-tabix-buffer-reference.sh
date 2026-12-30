#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-pysam4097-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4113/out/qualification.exit || exit 0
test "$(cat studies/4099/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/tabix4113.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4097/experiment.py "$w/input" "$base/zs-tabix4097/dm6.ncbiRefSeq.gtf.gz" >"$w/manifest.json";cmp studies/4097/out/result.json "$w/manifest.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4099/parent.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4099/out/candidate.patch)
blob=89a3c1c0cdb7bc338494760a0d0ff578072126f6
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4113/extract.py "$w/zeros3.go" "$w/oracle.go";gofmt -w "$w/oracle.go";cmp studies/4113/stock_oracle_test.go "$w/oracle.go"
export ZS4113_INPUT="$w/input"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4113 '^TestBacklogNativeTabixBuffer4113$' owner_helpers1467_test.go studies/4113/out
