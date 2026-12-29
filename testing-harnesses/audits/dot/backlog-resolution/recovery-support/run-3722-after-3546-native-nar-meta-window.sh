#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3722/out/qualification.exit;then exit 0;fi
for n in 3546 3697;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
w=$(mktemp -d "$TMPDIR/nar-meta3722.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3546/out/candidate.patch)
blob=$(cat studies/3546/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-nix-cache3550.sh
if ! test -f "$base/zs-nar3543/listing3588-fixtures/valid.nar";then python studies/3588/producer.py "$base" >"$w/reproduced3588.json";cmp studies/3588/out/result.json "$w/reproduced3588.json";fi
python studies/3722/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3722 '^TestBacklogNativeNAR(3546|Window3722)$' producer_guard235_test.go owner_helpers1467_test.go studies/3722/out
