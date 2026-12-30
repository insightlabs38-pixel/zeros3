#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4918/out/qualification.exit || exit 0
test "$(cat studies/4917/out/qualification.exit)" = 0
test "$(cat studies/4918/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4918.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4911_ROOT="$w/input";python studies/4911/restore.py "$ZS4911_ROOT";python studies/4912/reference.py "$ZS4911_ROOT" > "$w/raw.json";cmp studies/4912/out/reference.json "$w/raw.json";python studies/4916/reference.py "$ZS4911_ROOT" > "$w/reference.json";cmp studies/4916/out/reference.json "$w/reference.json"
export ZS4919_ROOT="$w/holdout";python studies/4919/restore.py "$ZS4919_ROOT";python studies/4920/reference.py "$ZS4919_ROOT" > "$w/holdout-raw.json";cmp studies/4920/out/reference.json "$w/holdout-raw.json";python studies/4921/reference.py "$ZS4919_ROOT" > "$w/holdout-ranges.json";cmp studies/4921/out/reference.json "$w/holdout-ranges.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4794 4795 4799 4917;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4917/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4918/transform.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4918 '^TestPostgresPairedSparseVector(4918|4922)$' producer_guard235_test.go owner_helpers1467_test.go studies/4918/out
