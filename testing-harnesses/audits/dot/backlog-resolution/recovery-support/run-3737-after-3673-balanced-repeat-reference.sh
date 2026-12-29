#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3737/out/qualification.exit;then exit 0;fi
test "$(cat studies/3673/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/balanced-repeat3737.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3673/out/candidate.patch)
blob=$(cat studies/3673/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
if ! test -x "$base/zs-android-sparse3535/root/usr/bin/img2simg";then bash recovery-support/restore-android-sparse3535.sh;fi
python studies/3649/producer.py "$base" >"$w/producers.json";cmp studies/3649/out/producers.json "$w/producers.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3737 '^TestBacklogAdjacentRepeatBalanced3737$' owner_helpers1467_test.go studies/3737/out
