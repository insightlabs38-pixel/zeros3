#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4613/out/qualification.exit || exit 0
test "$(cat studies/4612/out/qualification.exit)" = 0
test "$(cat studies/4613/out/syntax.exit)" = 0
w=$(mktemp -d "$TMPDIR/xfs4613.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4600_INPUT="$base/zs-xfs4600" ZS4605_INPUT="$w/producer" ZS4609_INPUT="$w/producer-node" PYTHONPATH="$base/zs-xfs4600/vendor"
python studies/4600/acquire.py "$ZS4600_INPUT" >"$w/acquire.txt";cmp studies/4600/out/acquire.txt "$w/acquire.txt"
python studies/4605/restore.py "$ZS4605_INPUT" >"$w/restore.txt";cmp studies/4605/out/restore.txt "$w/restore.txt"
python studies/4606/reference.py "$ZS4605_INPUT" >"$w/external.json";cmp studies/4606/out/result.json "$w/external.json"
python studies/4607/reference.py "$ZS4605_INPUT" >"$w/independent.json";cmp studies/4607/out/result.json "$w/independent.json"
python studies/4609/restore.py "$ZS4609_INPUT" >"$w/restore-node.txt";cmp studies/4609/out/restore.txt "$w/restore-node.txt"
python studies/4610/reference.py "$ZS4609_INPUT" >"$w/external-node.json";cmp studies/4610/out/result.json "$w/external-node.json"
python studies/4611/reference.py "$ZS4609_INPUT" >"$w/independent-node.json";cmp studies/4611/out/result.json "$w/independent-node.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4603/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4608/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4612/out/candidate.patch)
blob=$(cat studies/4612/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4613/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4613 '^(TestXFS(ScopedDirectory4603|BlockLeafDirectory4608|NodeDirectory4612)|TestBacklogNativeXFSImport4613)$' producer_guard235_test.go owner_helpers1467_test.go studies/4613/out
