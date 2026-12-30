#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4910/out/qualification.exit || exit 0
test "$(cat studies/4908/out/qualification.exit)" = 0
test "$(cat studies/4910/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4910.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4875_ROOT="$w/input";python studies/4875/restore.py "$ZS4875_ROOT";python studies/4876/reference.py "$ZS4875_ROOT" > "$w/reference.json";cmp studies/4876/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4794 4795 4854 4877 4908;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4908/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4910/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4910 '^TestPgvectorArrayLookup4910$' producer_guard235_test.go owner_helpers1467_test.go studies/4910/out
