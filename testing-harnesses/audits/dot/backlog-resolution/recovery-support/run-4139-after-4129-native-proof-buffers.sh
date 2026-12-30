#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4139_INPUT="$base/zs-fasta4133"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4139/out/qualification.exit || exit 0
test "$(cat studies/4129/out/qualification.exit)" = 0
test "$(cat studies/4135/out/qualification.exit)" = 0
bash studies/4133/acquire.sh "$ZS4139_INPUT"
w=$(mktemp -d "$TMPDIR/buffers4139.XXXXXX");trap 'rm -rf "$w"' EXIT
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
bash studies/4088/acquire.sh "$base/zs-genomic4088"
d="$base/zs-genomic4094";mkdir -p "$d";if ! test -f "$d/dm6.fa.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/dm6/bigZips/dm6.fa.gz -o "$d/dm6.fa.gz";fi
python studies/4088/producer.py "$w/unmasked" "$base/zs-genomic4088" >"$w/unmasked.json";cmp studies/4088/out/result.json "$w/unmasked.json"
python studies/4094/experiment.py "$w/masked" "$d" >"$w/masked.json";cmp studies/4094/out/result.json "$w/masked.json"
export ZS4115_MASKED="$w/masked"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4114 4115 4119 4129;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4129/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4139/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4139 '^TestBacklogNativeShortRecordScale4139$|^TestBacklogNativeFASTARecordView4115$' producer_guard235_test.go owner_helpers1467_test.go studies/4139/out
