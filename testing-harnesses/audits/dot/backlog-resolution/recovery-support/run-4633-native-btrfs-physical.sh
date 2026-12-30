#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4633/out/qualification.exit || exit 0
test "$(cat studies/4633/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/btrfs4633.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4630_INPUT="$base/zs-btrfs4630"
for p in zlib-single zstd-dup; do if test ! -f "$ZS4630_INPUT/$p/source.btrfs";then python studies/4630/restore.py "$ZS4630_INPUT" >"$w/restore.txt";break;fi;done
python studies/4629/acquire.py "$base/zs-btrfs4629" >"$w/acquire.txt";cmp studies/4629/out/acquire.txt "$w/acquire.txt"
python studies/4631/reference.py "$ZS4630_INPUT" "$base/zs-btrfs4629" >"$w/external.json";cmp studies/4631/out/result.json "$w/external.json"
python studies/4632/reference.py "$ZS4630_INPUT" >"$w/independent.json";cmp studies/4632/out/result.json "$w/independent.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4633/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4633 '^TestBtrfsPhysical' producer_guard235_test.go owner_helpers1467_test.go studies/4633/out
