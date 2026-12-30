#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off PYTHONPATH="$base/zs-duckdb4716/lib"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4749/out/qualification.exit || exit 0
test "$(cat studies/4747/out/qualification.exit)" = 0
test "$(cat studies/4749/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/duckdb4749.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4741_ROOT="$w/simple" ZS4717_ROOT="$w/ordinary"
python studies/4741/restore.py "$ZS4741_ROOT";python studies/4717/restore.py "$ZS4717_ROOT"
python studies/4737/reference.py "$ZS4717_ROOT" > "$w/old.json";cmp studies/4737/out/reference.json "$w/old.json"
python studies/4738/reference.py "$ZS4741_ROOT" > "$w/simple.json";cmp studies/4738/out/reference.json "$w/simple.json"
python studies/4739/reference.py "$ZS4741_ROOT" > "$w/simple-geometry.json";cmp studies/4739/out/reference.json "$w/simple-geometry.json"
python studies/4744/reference.py "$ZS4717_ROOT" > "$w/ordinary-geometry.json";cmp studies/4744/out/reference.json "$w/ordinary-geometry.json"
python studies/4740/reference.py "$ZS4741_ROOT" > "$w/simple-columns.json";cmp studies/4740/out/reference.json "$w/simple-columns.json"
python studies/4746/reference.py "$ZS4717_ROOT" > "$w/nested-columns.json";cmp studies/4746/out/reference.json "$w/nested-columns.json"
python studies/4748/reference.py "$ZS4717_ROOT" "$ZS4741_ROOT" > "$w/reference.json";cmp studies/4748/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4719 4741 4743 4745 4747;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4747/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4749/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4749 '^TestDuckDBPhysicalSegmentReader4749$' producer_guard235_test.go owner_helpers1467_test.go studies/4749/out
