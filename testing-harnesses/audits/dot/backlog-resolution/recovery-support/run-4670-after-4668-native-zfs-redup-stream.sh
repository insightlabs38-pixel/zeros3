#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4670/out/qualification.exit || exit 0
test "$(cat studies/4668/out/qualification.exit)" = 0
test "$(cat studies/4670/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/zfs4670.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4662_INPUT="$w/input"
python studies/4662/acquire.py "$ZS4662_INPUT" >"$w/acquire.txt";cmp studies/4662/out/acquire.txt "$w/acquire.txt"
python studies/4665/reference.py "$ZS4662_INPUT" "$base/zs-zfs4663" >"$w/expanded.txt";cmp studies/4665/out/result.json "$w/expanded.txt"
python studies/4669/reference.py "$ZS4662_INPUT" >"$w/reference.json";cmp studies/4669/out/result.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4667 4668;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4668/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4670/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4670 '^TestZFSSend(Directory4667|ByrefCatalog4668|Redup4670)$' producer_guard235_test.go owner_helpers1467_test.go studies/4670/out
