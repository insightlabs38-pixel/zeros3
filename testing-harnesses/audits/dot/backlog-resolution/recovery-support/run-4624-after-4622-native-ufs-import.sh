#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4624/out/qualification.exit || exit 0
test "$(cat studies/4622/out/qualification.exit)" = 0
test "$(cat studies/4624/out/syntax.exit)" = 0
w=$(mktemp -d "$TMPDIR/ufs4624.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4614_INPUT="$base/zs-ufs4614" ZS4619_INPUT="$w/producer"
python studies/4614/acquire.py "$ZS4614_INPUT" >"$w/acquire.txt";cmp studies/4614/out/acquire.txt "$w/acquire.txt"
python studies/4615/reference.py "$ZS4614_INPUT" >"$w/external.json";cmp studies/4615/out/result.json "$w/external.json"
python studies/4616/reference.py "$ZS4614_INPUT" >"$w/independent.json";cmp studies/4616/out/result.json "$w/independent.json"
python studies/4619/restore.py "$ZS4619_INPUT" >"$w/restore.txt";cmp studies/4619/out/restore.txt "$w/restore.txt"
python studies/4620/reference.py "$ZS4619_INPUT" "$ZS4614_INPUT" >"$w/4620.json";cmp studies/4620/out/result.json "$w/4620.json"
python studies/4621/reference.py "$ZS4619_INPUT" >"$w/4621.json";cmp studies/4621/out/result.json "$w/4621.json"
python studies/4623/reference.py "$ZS4614_INPUT" "$ZS4619_INPUT" >"$w/4623.json";cmp studies/4623/out/result.json "$w/4623.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4617/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4622/out/candidate.patch)
blob=$(cat studies/4622/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4624/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4624 '^(TestUFS(ScopedDirectory4617|Indirect4622)|TestBacklogNativeUFSImport4624)$' producer_guard235_test.go owner_helpers1467_test.go studies/4624/out
