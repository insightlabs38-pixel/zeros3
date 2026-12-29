#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3583/out/qualification.exit;then exit 0;fi
test "$(cat studies/3540/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/android-sparse-writer.XXXXXX");trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3540/out/candidate.patch);blob=$(cat studies/3540/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-android-sparse3535.sh
if ! test -f "$base/zs-android-sparse3535/writer3582/mixed-fill-a.simg";then python studies/3582/reference.py "$base" >"$base/zs-android-sparse3535/reproduced3582.json";cmp studies/3582/out/result.json "$base/zs-android-sparse3535/reproduced3582.json";fi
python studies/3583/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-early-checkpoint-20261229.sh "$w/zeros3.go" "$blob" studies/3583 '^TestBacklogNativeAndroidSparseWrite3583$' producer_guard235_test.go owner_helpers1467_test.go studies/3583/out
