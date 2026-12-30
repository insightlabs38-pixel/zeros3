#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4649/out/qualification.exit || exit 0
for n in 4633 4635 4639;do test "$(cat "studies/$n/out/qualification.exit")" = 0;done
test "$(cat studies/4649/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/btrfs4649.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4630_INPUT="$base/zs-btrfs4630" ZS4636_INPUT="$base/zs-btrfs4636"
unset ZS4635_ZLIB_ONLY ZS4649_RAW_ONLY
for p in zlib-single zstd-dup;do if test ! -f "$ZS4630_INPUT/$p/source.btrfs";then python studies/4630/restore.py "$ZS4630_INPUT" >"$w/restore.txt";cmp studies/4630/out/restore.txt "$w/restore.txt";break;fi;done
if test ! -f "$ZS4636_INPUT/source.btrfs";then python studies/4636/restore.py "$ZS4636_INPUT" >"$w/restore2.txt";cmp studies/4636/out/restore.txt "$w/restore2.txt";fi
python studies/4648/reference.py "$ZS4636_INPUT" >"$w/reference.json";cmp studies/4648/out/result.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4633/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/4633/out/final-engine.txt)"
mkdir "$w/subvolume";cp "$w/zeros3.go" "$w/subvolume/zeros3.go";cp "$w/zeros3.go" "$w/transformed-subvolume.go"
(cd "$w/subvolume";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4639/out/candidate.patch)
test "$(git hash-object "$w/subvolume/zeros3.go")" = "$(cat studies/4639/out/final-engine.txt)"
python studies/4639/transform.py "$w/transformed-subvolume.go";cmp "$w/subvolume/zeros3.go" "$w/transformed-subvolume.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4635/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/4635/out/final-engine.txt)"
# Verify the exact accepted transformation independently before applying it
# to the named other parent; only the new independent view patch is stored.
python studies/4639/transform.py "$w/zeros3.go"
blob=$(git hash-object "$w/zeros3.go")
printf "4633 %s\n4635 %s\n4639 %s\nnamed-parent %s\n" "$(cat studies/4633/out/final-engine.txt)" "$(cat studies/4635/out/final-engine.txt)" "$(cat studies/4639/out/final-engine.txt)" "$blob" >studies/4649/out/named-parent.txt
python studies/4649/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4649 '^TestBtrfs(PhysicalDirectory4633|DataRange4635|SubvolumeDirectory4639|RootScopedViews4649)$' producer_guard235_test.go owner_helpers1467_test.go studies/4649/out
