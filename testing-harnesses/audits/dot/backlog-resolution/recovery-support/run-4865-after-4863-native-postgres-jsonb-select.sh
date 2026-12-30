#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4865/out/qualification.exit || exit 0
test "$(cat studies/4863/out/qualification.exit)" = 0
test "$(cat studies/4865/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4865.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4861_ROOT="$w/input";python studies/4861/restore.py "$ZS4861_ROOT";python studies/4864/reference.py "$ZS4861_ROOT" > "$w/reference.json";cmp studies/4864/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4794 4795 4854 4860 4863;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4863/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4865/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4865 '^TestPostgresJSONBSelection4865$' producer_guard235_test.go owner_helpers1467_test.go studies/4865/out
