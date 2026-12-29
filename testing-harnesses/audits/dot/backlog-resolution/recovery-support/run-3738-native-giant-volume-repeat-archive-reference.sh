#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3738/out/qualification.exit;then exit 0;fi
for n in 3675 3792;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
test "$(cat studies/3792/out/final-engine.txt)" = "$(cat studies/3735/out/candidate-engine.txt)"
w=$(mktemp -d "$TMPDIR/giant-archive3738.XXXXXX");trap 'rm -rf "$w"' EXIT
bash recovery-support/compose-3738-giant-archive-reference.sh "$w"
blob=$(git hash-object "$w/zeros3.go")
printf '%s\n' "$blob" >studies/3738/out/composed-engine.txt
if ! test -x "$base/zs-android-sparse3535/root/usr/bin/img2simg";then bash recovery-support/restore-android-sparse3535.sh;fi
python studies/3654/producer.py "$base" >"$w/producer.json";cmp studies/3654/out/producer.json "$w/producer.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3738 '^TestBacklogNativeGiantRepeatArchive3738$' owner_helpers1467_test.go studies/3738/out
