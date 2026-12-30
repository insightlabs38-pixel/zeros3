#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4917/out/qualification.exit || exit 0
test "$(cat studies/4799/out/qualification.exit)" = 0
test "$(cat studies/4917/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4917.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4911_ROOT="$w/input";python studies/4911/restore.py "$ZS4911_ROOT";python studies/4912/reference.py "$ZS4911_ROOT" > "$w/raw.json";cmp studies/4912/out/reference.json "$w/raw.json";python studies/4916/reference.py "$ZS4911_ROOT" > "$w/reference.json";cmp studies/4916/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4794 4795 4799;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4799/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4917/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4917 '^TestPostgresExternalSparseVector4917$' producer_guard235_test.go owner_helpers1467_test.go studies/4917/out
