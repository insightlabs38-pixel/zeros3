#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4807/out/qualification.exit || exit 0
test "$(cat studies/4794/out/qualification.exit)" = 0
test "$(cat studies/4807/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4807.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4805_ROOT="$w/input";python studies/4805/restore.py "$ZS4805_ROOT";python studies/4806/reference.py "$ZS4805_ROOT" > "$w/reference.json";cmp studies/4806/out/reference.json "$w/reference.json"
export ZS4808_ROOT="$w/wide";python studies/4808/restore.py "$ZS4808_ROOT";python studies/4809/reference.py "$ZS4808_ROOT" > "$w/wide-reference.json";cmp studies/4809/out/reference.json "$w/wide-reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4794/out/candidate.patch)
blob=$(cat studies/4794/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4807/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4807 '^TestPostgresVisibilityRange4807$|^TestPostgresVisibilityWide4809$' producer_guard235_test.go owner_helpers1467_test.go studies/4807/out
