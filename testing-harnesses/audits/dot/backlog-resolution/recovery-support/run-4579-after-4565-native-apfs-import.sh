#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4579/out/qualification.exit || exit 0
test "$(cat studies/4565/out/qualification.exit)" = 0
test "$(cat studies/4579/out/syntax.exit)" = 0
w=$(mktemp -d "$TMPDIR/apfs4579.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4553/acquire.py "$base/zs-fs4553" >"$w/acquire.txt";cmp studies/4553/out/acquire.txt "$w/acquire.txt"
python studies/4557/acquire.py "$base/zs-apfs4557" >"$w/wheel.txt";cmp studies/4557/out/acquire.txt "$w/wheel.txt"
export ZS4553_INPUT="$base/zs-fs4553" PYTHONPATH="$base/zs-apfs4557/vendor"
python studies/4558/reference.py "$ZS4553_INPUT" >"$w/4558.json";cmp studies/4558/out/result.json "$w/4558.json"
python studies/4559/reference.py "$ZS4553_INPUT" >"$w/4559.json";cmp studies/4559/out/result.json "$w/4559.json"
python studies/4560/reference.py "$ZS4553_INPUT" >"$w/4560.json";cmp studies/4560/out/result.json "$w/4560.json"
for xid in 2 3 4;do python studies/4563/reference.py "$ZS4553_INPUT" "$xid" >"$w/external-xid$xid.json";cmp studies/4563/out/xid$xid.json "$w/external-xid$xid.json";python studies/4564/reference.py "$ZS4553_INPUT" "$xid" >"$w/independent-xid$xid.json";cmp studies/4564/out/xid$xid.json "$w/independent-xid$xid.json";done
python studies/4578/reference.py "$ZS4553_INPUT" >"$w/plan.json";cmp studies/4578/out/result.json "$w/plan.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4561/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4562/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4565/out/candidate.patch)
blob=$(cat studies/4565/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4579/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4579 '^(TestAPFS(Checkpoint4561|LeafDirectory4562|Historical4565)|TestBacklogNativeAPFSImport4579)$' producer_guard235_test.go owner_helpers1467_test.go studies/4579/out
