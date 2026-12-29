#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3726/out/qualification.exit;then exit 0;fi
test "$(cat studies/3661/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/relative3726.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3661/out/candidate.patch)
blob=$(cat studies/3661/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
if ! test -x "$base/zs-android-sparse3535/root/usr/bin/img2simg";then bash recovery-support/restore-android-sparse3535.sh;fi
python studies/3654/producer.py "$base" >"$w/producerA.json";cmp studies/3654/out/producer.json "$w/producerA.json"
python studies/3726/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3726 '^TestBacklogNativeRelativeClone(Kinds)?3726$' producer_guard235_test.go owner_helpers1467_test.go studies/3726/out
