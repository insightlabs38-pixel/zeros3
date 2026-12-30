#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4593/out/qualification.exit || exit 0
test "$(cat studies/4586/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/hfs4593.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4583_INPUT="$base/zs-hfs4583" ZS4590_INPUT="$w/partitions"
python studies/4583/acquire.py "$ZS4583_INPUT" >"$w/acquire1.txt";cmp studies/4583/out/acquire.txt "$w/acquire1.txt"
python studies/4587/acquire.py "$base/zs-modi4587" >"$w/acquire2.txt";cmp studies/4587/out/acquire.txt "$w/acquire2.txt"
PYTHONPATH="$base/zs-modi4587/vendor" python studies/4588/reference.py "$ZS4583_INPUT" "$w/virtual" >"$w/4588.json";cmp studies/4588/out/result.json "$w/4588.json"
python studies/4589/reference.py "$ZS4583_INPUT" "$w/virtual" >"$w/4589.json";cmp studies/4589/out/result.json "$w/4589.json"
python studies/4590/reference.py "$w/virtual" "$ZS4590_INPUT" >"$w/4590.json";cmp studies/4590/out/result.json "$w/4590.json"
PYTHONPATH="$base/zs-hfs4583/vendor" python studies/4591/reference.py "$ZS4590_INPUT" >"$w/4591.json";cmp studies/4591/out/result.json "$w/4591.json"
python studies/4592/reference.py "$ZS4590_INPUT" >"$w/4592.json";cmp studies/4592/out/result.json "$w/4592.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4586/out/candidate.patch)
blob=$(cat studies/4586/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4593 '^TestHFSPlusPartitionControls4593$' owner_helpers1467_test.go studies/4593/out
