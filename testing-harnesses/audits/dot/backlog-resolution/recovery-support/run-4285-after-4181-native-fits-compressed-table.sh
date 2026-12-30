#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4285/out/qualification.exit || exit 0
test "$(cat studies/4181/out/qualification.exit)" = 0
test "$(cat studies/4285/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/fitstable4285.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4252_INPUT="$base/zs-fits4252" ZS4282_INPUT="$w/gzip2" ZS4284_INPUT="$w/variants"
bash studies/4252/acquire.sh "$ZS4252_INPUT" > "$w/source.sha256";cmp studies/4252/out/source.sha256 "$w/source.sha256"
python studies/4282/producer.py "$ZS4252_INPUT" "$ZS4282_INPUT" > "$w/gzip2.json";cmp studies/4282/out/result.json "$w/gzip2.json"
python studies/4283/reference.py "$ZS4252_INPUT" "$ZS4282_INPUT" > "$w/gzip2-cols.json";cmp studies/4283/out/result.json "$w/gzip2-cols.json"
python studies/4284/producer.py "$ZS4252_INPUT" "$ZS4284_INPUT" > "$w/variant.json";cmp studies/4284/out/result.json "$w/variant.json"
python studies/4284/reference.py "$ZS4252_INPUT" "$ZS4284_INPUT" > "$w/variant-cols.json";cmp studies/4284/out/column-reference.json "$w/variant-cols.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4179 4181;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4181/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4285/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4285 '^TestBacklogNativeFITSCompressedTable4285$' producer_guard235_test.go owner_helpers1467_test.go studies/4285/out
