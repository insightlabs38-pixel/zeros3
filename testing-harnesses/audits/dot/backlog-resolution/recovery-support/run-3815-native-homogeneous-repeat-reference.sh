#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3815/out/qualification.exit;then exit 0;fi
test "$(cat studies/3737/out/qualification.exit)" = 0
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
w=$(mktemp -d "$TMPDIR/homogeneous3815.XXXXXX");trap 'rm -rf "$w"' EXIT
if ! test -x "$base/zs-android-sparse3535/root/usr/bin/img2simg";then bash recovery-support/restore-android-sparse3535.sh;fi
python studies/3649/producer.py "$base" >"$w/producers.json";cmp studies/3649/out/producers.json "$w/producers.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go "$blob" studies/3815 '^TestBacklogHomogeneousRepeat3815$' owner_helpers1467_test.go studies/3815/out
