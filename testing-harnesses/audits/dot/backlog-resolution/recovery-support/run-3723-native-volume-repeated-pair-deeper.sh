#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3723/out/qualification.exit;then exit 0;fi
w=$(mktemp -d "$TMPDIR/pair3723.XXXXXX");trap 'rm -rf "$w"' EXIT
if ! test -x "$base/zs-android-sparse3535/root/usr/bin/img2simg";then bash recovery-support/restore-android-sparse3535.sh;fi
python studies/3654/producer.py "$base" >"$w/producerA.json";cmp studies/3654/out/producer.json "$w/producerA.json"
python studies/3659/producer.py "$base" >"$w/producerB.json";cmp studies/3659/out/producer.json "$w/producerB.json"
python studies/3723/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3723 '^TestBacklogNativeRepeatedPair((Diff|Random)3660|Admission3723)$' producer_guard235_test.go owner_helpers1467_test.go studies/3723/out
