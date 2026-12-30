#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4924/out/qualification.exit || exit 0
test "$(cat studies/4918/out/qualification.exit)" = 0
test "$(cat studies/4924/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4924.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4911_ROOT="$w/input";python studies/4911/restore.py "$ZS4911_ROOT";python studies/4912/reference.py "$ZS4911_ROOT" > "$w/raw.json";cmp studies/4912/out/reference.json "$w/raw.json";python studies/4916/reference.py "$ZS4911_ROOT" > "$w/reference.json";cmp studies/4916/out/reference.json "$w/reference.json"
export ZS4919_ROOT="$w/holdout";python studies/4919/restore.py "$ZS4919_ROOT";python studies/4920/reference.py "$ZS4919_ROOT" > "$w/holdout-raw.json";cmp studies/4920/out/reference.json "$w/holdout-raw.json";python studies/4921/reference.py "$ZS4919_ROOT" > "$w/holdout-ranges.json";cmp studies/4921/out/reference.json "$w/holdout-ranges.json"
python studies/4923/reference.py "$ZS4919_ROOT" > "$w/coords.json";cmp studies/4923/out/reference.json "$w/coords.json"
export ZS4926_ROOT="$w/real";python studies/4926/restore.py "$ZS4926_ROOT";python studies/4927/reference.py "$ZS4926_ROOT" > "$w/real-raw.json";cmp studies/4927/out/reference.json "$w/real-raw.json";python studies/4928/reference.py "$ZS4926_ROOT" > "$w/real-ordinal.json";cmp studies/4928/out/reference.json "$w/real-ordinal.json";python studies/4929/reference.py "$ZS4926_ROOT" > "$w/real-coords.json";cmp studies/4929/out/reference.json "$w/real-coords.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4794 4795 4799 4917 4918;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4918/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4924/transform.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4924 '^TestPostgresSparseCoordinate(4924|4925|4930)$' producer_guard235_test.go owner_helpers1467_test.go studies/4924/out
