#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4095/out/qualification.exit || exit 0
test "$(cat studies/4095/out/witness.exit)" = 0
w=$(mktemp -d "$TMPDIR/fasta4095.XXXXXX");trap 'rm -rf "$w"' EXIT
d="$base/zs-genomic4094";mkdir -p "$d";if ! test -f "$d/dm6.fa.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/dm6/bigZips/dm6.fa.gz -o "$d/dm6.fa.gz";fi
echo "2fcace3b24c50300d8ced6ad8fb465ac51cb4820cc20ad6ff801aabd7046aa82  $d/dm6.fa.gz"|sha256sum -c -
python studies/4095/witness.py "$w/input" "$d" >"$w/manifest.json";cmp studies/4095/out/manifest.json "$w/manifest.json"
export ZS4095_INPUT="$w/input"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4095 '^TestBacklogNativeFASTACase4095$' owner_helpers1467_test.go studies/4095/out
