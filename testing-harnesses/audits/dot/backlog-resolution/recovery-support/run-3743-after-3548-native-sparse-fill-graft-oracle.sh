#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3743/out/qualification.exit;then exit 0;fi
test "$(cat studies/3675/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/sparse3676.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";for n in 3540 3548;do test "$(cat studies/$n/out/qualification.exit)" = 0;(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)";done
blob=$(git hash-object "$w/zeros3.go")
bash recovery-support/restore-android-sparse3535.sh
python studies/3654/producer.py "$base" >"$w/producer.json";cmp studies/3654/out/producer.json "$w/producer.json"
python studies/3743/producer_crc.py "$base" >"$w/producer-crc.json";cmp studies/3743/out/producer.json "$w/producer-crc.json"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3743 '^TestBacklog(NativeAndroidSparseImport3548|SparseFillNative3743)$' producer_guard235_test.go owner_helpers1467_test.go studies/3743/out
