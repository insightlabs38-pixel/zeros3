#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3735/out/qualification.exit;then exit 0;fi
for n in 3734 3736;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
test "$(cat studies/3735/out/reader.exit)" = 0
test -f studies/3736/out/legacy.zsa && test -f studies/3736/out/fixture.json
w=$(mktemp -d "$TMPDIR/volume-repeat3735.XXXXXX");trap 'rm -rf "$w"' EXIT
if ! test -x "$base/zs-android-sparse3535/root/usr/bin/img2simg";then bash recovery-support/restore-android-sparse3535.sh;fi
python studies/3649/producer.py "$base" >"$w/repeat.json";cmp studies/3649/out/producers.json "$w/repeat.json"
python studies/3654/producer.py "$base" >"$w/mixed.json";cmp studies/3654/out/producer.json "$w/mixed.json"
python studies/3735/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3735 '^TestBacklogNativeRepeatArchive(Legacy|GiantPlan|Mixed)?3735$' producer_guard235_test.go owner_helpers1467_test.go studies/3735/out
