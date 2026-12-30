#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4599/out/qualification.exit || exit 0
test "$(cat studies/4598/out/qualification.exit)" = 0
test "$(cat studies/4586/out/qualification.exit)" = 0
test "$(cat studies/4599/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/udif4599.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4583_INPUT="$base/zs-hfs4583" ZS4597_INPUT="$w/control" PYTHONPATH="$base/zs-modi4587/vendor"
python studies/4583/acquire.py "$ZS4583_INPUT" >"$w/acquire1.txt";cmp studies/4583/out/acquire.txt "$w/acquire1.txt"
python studies/4587/acquire.py "$base/zs-modi4587" >"$w/acquire2.txt";cmp studies/4587/out/acquire.txt "$w/acquire2.txt"
python studies/4588/reference.py "$ZS4583_INPUT" "$w/virtual" >"$w/4588.json";cmp studies/4588/out/result.json "$w/4588.json"
python studies/4589/reference.py "$ZS4583_INPUT" "$w/virtual" >"$w/4589.json";cmp studies/4589/out/result.json "$w/4589.json"
python studies/4597/producer.py "$ZS4583_INPUT" "$ZS4597_INPUT" >"$w/control.json";cmp studies/4597/out/result.json "$w/control.json"
# Independently verify both exact named dependency chains before the
# test-only overlay. No cumulative production patch is created.
cp /tmp/zs-base235/zeros3.go "$w/hfs.go";(cd "$w";patch --fuzz=0 hfs.go </tmp/zs-resume/studies/4586/out/candidate.patch)
test "$(git hash-object "$w/hfs.go")" = "$(cat studies/4586/out/final-engine.txt)"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4596/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4598/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/4598/out/final-engine.txt)"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4586/out/candidate.patch)
blob=$(git hash-object "$w/zeros3.go")
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4599 '^TestUDIFHFSProjection4599$' owner_helpers1467_test.go studies/4599/out
