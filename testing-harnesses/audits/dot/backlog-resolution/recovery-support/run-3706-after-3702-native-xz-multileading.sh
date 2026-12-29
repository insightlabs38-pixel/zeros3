#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3706/out/qualification.exit;then exit 0;fi
w=$(mktemp -d "$TMPDIR/multileading3706.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
for n in 3539 3523 3525 3702;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)";done
if ! test -f "$base/zs-xz-chain3705/go-owner.raw";then python studies/3705/producer.py "$base" >"$w/p3705.json";cmp studies/3703/out/result.json "$w/p3705.json";fi
if ! test -f "$base/zs-bcj-fixtures3701/arm-0-0.raw";then python studies/3701/producer.py "$base" >"$w/p3701.json";cmp studies/3700/out/result.json "$w/p3701.json";fi
python studies/3702/producer.py "$base" >"$w/p3702.json";cmp studies/3702/out/producers.json "$w/p3702.json"
python studies/3706/producer.py "$base" >"$w/p3706.json";cmp studies/3706/out/producers.json "$w/p3706.json"
python studies/3706/materialize.py "$w/zeros3.go"
blob=$(cat studies/3702/out/final-engine.txt)
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3706 '^TestBacklogNativeXZArch3706$' producer_guard235_test.go owner_helpers1467_test.go studies/3706/out
