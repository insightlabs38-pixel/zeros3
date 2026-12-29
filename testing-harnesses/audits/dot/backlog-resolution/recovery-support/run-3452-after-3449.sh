#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3452/out/qualification.exit;then exit 0;fi
if ! test -f studies/3449/out/qualification.exit || test "$(cat studies/3449/out/qualification.exit)" != 0;then echo 'Wait for exact qualified 3449';exit 0;fi
w=$(mktemp -d /tmp/zs-exfat-project3452.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3434/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3449/out/candidate.patch);blob=$(cat studies/3449/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-exfat3440.sh
p="$base/zs-exfat3435/valid-tail3442.img";if ! test -f "$p" || ! echo "9c082e1cf37e72babe643f6cfd407bbd90617891b9a0bb05bd36166b5511094c  $p"|sha256sum -c --status;then python studies/3442/controlled.py "$base" > "$base/zs-exfat3435/reproduced3442.json";cmp "$base/zs-exfat3435/reproduced3442.json" studies/3442/out/result.json;fi
python studies/3452/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3452 '^TestBacklogNativeExFATProjection3452$' producer_guard235_test.go owner_helpers1467_test.go studies/3452/out
