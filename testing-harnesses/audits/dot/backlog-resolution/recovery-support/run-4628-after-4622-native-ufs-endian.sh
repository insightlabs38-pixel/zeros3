#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4628/out/qualification.exit || exit 0
test "$(cat studies/4622/out/qualification.exit)" = 0
test "$(cat studies/4628/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/ufs4628.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4614_INPUT="$base/zs-ufs4614" ZS4619_INPUT="$w/producer" ZS4625_INPUT="$w/producer-be"
python studies/4614/acquire.py "$ZS4614_INPUT" >"$w/acquire.txt";cmp studies/4614/out/acquire.txt "$w/acquire.txt"
python studies/4615/reference.py "$ZS4614_INPUT" >"$w/external.json";cmp studies/4615/out/result.json "$w/external.json"
python studies/4616/reference.py "$ZS4614_INPUT" >"$w/independent.json";cmp studies/4616/out/result.json "$w/independent.json"
python studies/4619/restore.py "$ZS4619_INPUT" >"$w/restore.txt";cmp studies/4619/out/restore.txt "$w/restore.txt"
python studies/4620/reference.py "$ZS4619_INPUT" "$ZS4614_INPUT" >"$w/4620.json";cmp studies/4620/out/result.json "$w/4620.json"
python studies/4621/reference.py "$ZS4619_INPUT" >"$w/4621.json";cmp studies/4621/out/result.json "$w/4621.json"
python studies/4625/restore.py "$ZS4625_INPUT" >"$w/restore-be.txt";cmp studies/4625/out/restore.txt "$w/restore-be.txt"
python studies/4626/reference.py "$ZS4625_INPUT" "$ZS4614_INPUT" >"$w/4626.json";cmp studies/4626/out/result.json "$w/4626.json"
python studies/4627/reference.py "$ZS4625_INPUT" >"$w/4627.json";cmp studies/4627/out/result.json "$w/4627.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4617/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4622/out/candidate.patch)
blob=$(cat studies/4622/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4628/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4628 '^TestUFS(ScopedDirectory4617|Indirect4622|BigEndian4628)$' producer_guard235_test.go owner_helpers1467_test.go studies/4628/out
