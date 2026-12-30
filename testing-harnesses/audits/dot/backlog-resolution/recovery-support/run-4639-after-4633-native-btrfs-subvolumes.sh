#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4639/out/qualification.exit || exit 0
test "$(cat studies/4633/out/qualification.exit)" = 0
test "$(cat studies/4639/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/btrfs4639.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4630_INPUT="$base/zs-btrfs4630" ZS4636_INPUT="$base/zs-btrfs4636"
for p in zlib-single zstd-dup;do if test ! -f "$ZS4630_INPUT/$p/source.btrfs";then python studies/4630/restore.py "$ZS4630_INPUT" >"$w/restore.txt";cmp studies/4630/out/restore.txt "$w/restore.txt";break;fi;done
if test ! -f "$ZS4636_INPUT/source.btrfs";then python studies/4636/restore.py "$ZS4636_INPUT" >"$w/restore2.txt";cmp studies/4636/out/restore.txt "$w/restore2.txt";fi
python studies/4638/reference.py "$ZS4636_INPUT" >"$w/reference.json";cmp studies/4638/out/result.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4633/out/candidate.patch)
blob=$(cat studies/4633/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4639/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4639 '^TestBtrfs(PhysicalDirectory4633|SubvolumeDirectory4639)$' producer_guard235_test.go owner_helpers1467_test.go studies/4639/out
