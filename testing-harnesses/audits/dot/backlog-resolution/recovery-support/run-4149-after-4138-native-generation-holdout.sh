#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4149/out/qualification.exit || exit 0
test "$(cat studies/4138/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/fasta4149.XXXXXX");trap 'rm -rf "$w"' EXIT
bash studies/4088/acquire.sh "$base/zs-genomic4088"
d="$base/zs-genomic4094";mkdir -p "$d";if ! test -f "$d/dm6.fa.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/dm6/bigZips/dm6.fa.gz -o "$d/dm6.fa.gz";fi
python studies/4088/producer.py "$w/unmasked" "$base/zs-genomic4088" >"$w/unmasked.json";cmp studies/4088/out/result.json "$w/unmasked.json"
python studies/4094/experiment.py "$w/masked" "$d" >"$w/masked.json";cmp studies/4094/out/result.json "$w/masked.json"
export ZS4119_MASKED="$w/masked" ZS4119_UNMASKED="$w/unmasked"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";for n in 4114 4115 4119 4129 4138;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4138/out/final-engine.txt)
test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4149 '^TestBacklogNativeFASTAFileView4119$' owner_helpers1467_test.go studies/4149/out
