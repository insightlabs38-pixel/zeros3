#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3589/out/qualification.exit;then exit 0;fi
test "$(cat studies/3546/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/nar-listing.XXXXXX");trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3546/out/candidate.patch);blob=$(cat studies/3546/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-nix-cache3550.sh
if ! test -d "$base/zs-nar3543/fanout3580-raw";then python studies/3580/producer.py "$base" >"$base/zs-nar3543/reproduced3580.json";cmp studies/3580/out/producers.json "$base/zs-nar3543/reproduced3580.json";fi
if ! test -d "$base/zs-nar3543/listing3587-none";then python studies/3587/producer.py "$base" >"$base/zs-nar3543/reproduced3587.json";cmp studies/3587/out/result.json "$base/zs-nar3543/reproduced3587.json";fi
if ! test -d "$base/zs-nar3543/listing3588-fixtures";then python studies/3588/producer.py "$base" >"$base/zs-nar3543/reproduced3588.json";cmp studies/3588/out/result.json "$base/zs-nar3543/reproduced3588.json";fi
python studies/3589/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-early-checkpoint-20261229.sh "$w/zeros3.go" "$blob" studies/3589 '^TestBacklogNativeNARListing3589$' producer_guard235_test.go owner_helpers1467_test.go studies/3589/out
