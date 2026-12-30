#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4880/out/qualification.exit || exit 0
test "$(cat studies/4877/out/qualification.exit)" = 0
test "$(cat studies/4880/out/preflight.exit)" = 0
test "$(cat studies/4883/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/pg4880.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4878_ROOT="$w/input" ZS4881_ROOT="$w/holdout";python studies/4878/restore.py "$ZS4878_ROOT";python studies/4881/restore.py "$ZS4881_ROOT";python studies/4879/reference.py "$ZS4878_ROOT" > "$w/reference.json";cmp studies/4879/out/reference.json "$w/reference.json";python studies/4882/reference.py "$ZS4881_ROOT" > "$w/holdout.json";cmp studies/4882/out/reference.json "$w/holdout.json"
export ZS4898_ROOT="$w/unique";python studies/4898/restore.py "$ZS4898_ROOT";python studies/4900/reference.py "$ZS4898_ROOT" > "$w/unique.json";cmp studies/4900/out/reference.json "$w/unique.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4794 4795 4854 4877;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4877/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4880/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4880 '^TestPostgresHNSWDirectory4880$|^TestPostgresHNSWLifecycle4883$|^TestPostgresHNSWUnique4901$' producer_guard235_test.go owner_helpers1467_test.go studies/4880/out
