#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4661/out/qualification.exit || exit 0
test "$(cat studies/4660/out/qualification.exit)" = 0
test "$(cat studies/4661/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/btrfs4661.XXXXXX");trap 'rm -rf "$w"' EXIT
unset ZS4661_ZLIB_ONLY
python studies/4659/reference.py studies/4658/fixtures/protocol-v2-control.stream >"$w/reference.json";cmp studies/4659/out/result.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4652 4660;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4660/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4661/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4661 '^TestBtrfsSendV2WriteProjections4661$' producer_guard235_test.go owner_helpers1467_test.go studies/4661/out
