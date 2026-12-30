#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4699/out/qualification.exit || exit 0
test "$(cat studies/4693/out/qualification.exit)" = 0
test "$(cat studies/4699/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/lmdb4699.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4689_BASE="$w/input"
python studies/4689/restore.py "$ZS4689_BASE" >"$w/restore.txt";cmp studies/4689/out/restore.txt "$w/restore.txt"
python studies/4686/acquire.py "$base/zs-lmdb4686" >"$w/tool.txt";cmp studies/4686/out/acquire.txt "$w/tool.txt"
export ZS4698_ROOT="$w/reverse";python studies/4698/restore.py "$ZS4698_ROOT";PYTHONPATH="$base/zs-lmdb4686/3.0.0" python studies/4698/reference.py "$ZS4698_ROOT" >"$w/reference.json";cmp studies/4698/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4691/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4693/out/candidate.patch)
blob=$(cat studies/4693/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4699/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4699 '^TestLMDB09(Directory4691|PointView4693|NamedReverse4699)$' producer_guard235_test.go owner_helpers1467_test.go studies/4699/out
