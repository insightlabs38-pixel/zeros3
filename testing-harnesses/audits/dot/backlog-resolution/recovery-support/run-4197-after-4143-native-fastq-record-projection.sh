#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4143_INPUT="$base/zs-fastq4141" ZS4144_INPUT="$base/zs-fastq4144"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4197/out/qualification.exit || exit 0
test "$(cat studies/4143/out/qualification.exit)" = 0
test "$(cat studies/4197/out/preflight.exit)" = 0
bash studies/4141/acquire.sh "$ZS4143_INPUT";bash studies/4144/acquire.sh "$ZS4144_INPUT"
(cd "$ZS4143_INPUT";sha256sum -c /tmp/zs-resume/studies/4141/out/source.sha256)
(cd "$ZS4144_INPUT";sha256sum -c /tmp/zs-resume/studies/4144/out/source.sha256)
w=$(mktemp -d "$TMPDIR/fastq4197.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4196/reference.py "$ZS4143_INPUT" "$ZS4144_INPUT" > "$w/manifest.json";cmp studies/4196/out/result.json "$w/manifest.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4142 4143;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4143/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4197/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4197 '^TestBacklogNativeFASTQRecordProjection4197$' producer_guard235_test.go owner_helpers1467_test.go studies/4197/out
