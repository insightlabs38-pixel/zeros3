#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3496/out/qualification.exit;then exit 0;fi
for n in 3464 3466;do test "$(cat studies/$n/out/qualification.exit)" = 0;done
w=$(mktemp -d /tmp/zs-erofs-hybrid3496.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 3464 3466;do patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch;done);blob=$(cat studies/3466/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-erofs-sparse3472.sh
d="$base/zs-erofs3448";if ! test -f "$d/hybrid3495-holdout/large-sparse.bin";then
 mkdir -p "$d/hybrid3495-holdout";cp -a "$d/source/." "$d/hybrid3495-holdout/";cp --sparse=always "$d/sparse3472/source/sparse.bin" "$d/hybrid3495-holdout/large-sparse.bin";cp --reflink=auto "$d/source/repeat.bin" "$d/hybrid3495-holdout/repeat-copy.bin";touch -d @1610000000 "$d/hybrid3495-holdout/" "$d/hybrid3495-holdout/large-sparse.bin" "$d/hybrid3495-holdout/repeat-copy.bin"
fi
python studies/3496/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3496 '^TestBacklogNativeEROFSChunkWriter3496$' producer_guard235_test.go owner_helpers1467_test.go studies/3496/out
