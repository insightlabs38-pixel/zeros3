#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4114/out/qualification.exit || exit 0
test "$(cat studies/4114/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/fasta4114.XXXXXX");trap 'rm -rf "$w"' EXIT
bash studies/4088/acquire.sh "$base/zs-genomic4088"
d="$base/zs-genomic4094";mkdir -p "$d";if ! test -f "$d/dm6.fa.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/dm6/bigZips/dm6.fa.gz -o "$d/dm6.fa.gz";fi
python studies/4088/producer.py "$w/unmasked" "$base/zs-genomic4088" >"$w/unmasked.json";cmp studies/4088/out/result.json "$w/unmasked.json"
python studies/4094/experiment.py "$w/masked" "$d" >"$w/masked.json";cmp studies/4094/out/result.json "$w/masked.json"
export ZS4114_UNMASKED="$w/unmasked" ZS4114_MASKED="$w/masked"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4114 '^TestBacklogNativeFASTARecordCodec4114$' producer_guard235_test.go owner_helpers1467_test.go studies/4114/out
