#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4848/out/qualification.exit || exit 0
test "$(cat studies/4846/out/qualification.exit)" = 0
test "$(cat studies/4848/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4848.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4831_ROOT="$w/switched" ZS4838_ROOT="$w/continuous";python studies/4831/restore.py "$ZS4831_ROOT";python studies/4838/restore.py "$ZS4838_ROOT";python studies/4847/reference.py > "$w/reference.json";cmp studies/4847/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4833 4835 4843 4846;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4846/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4848/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4848 '^TestPostgresWALCachedWalk4848$' producer_guard235_test.go owner_helpers1467_test.go studies/4848/out
