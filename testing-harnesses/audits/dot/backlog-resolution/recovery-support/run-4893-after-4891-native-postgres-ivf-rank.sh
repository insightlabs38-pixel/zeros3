#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4893/out/qualification.exit || exit 0
test "$(cat studies/4891/out/qualification.exit)" = 0
test "$(cat studies/4893/out/preflight.exit)" = 0

w=$(mktemp -d "$TMPDIR/pg4893.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4878_ROOT="$w/input" ZS4881_ROOT="$w/holdout";python studies/4878/restore.py "$ZS4878_ROOT";python studies/4881/restore.py "$ZS4881_ROOT";python studies/4879/reference.py "$ZS4878_ROOT" > "$w/reference.json";cmp studies/4879/out/reference.json "$w/reference.json";python studies/4882/reference.py "$ZS4881_ROOT" > "$w/holdout.json";cmp studies/4882/out/reference.json "$w/holdout.json"
export ZS4887_ROOT="$w/wide";python studies/4887/restore.py "$ZS4887_ROOT";python studies/4888/reference.py "$ZS4887_ROOT" > "$w/wide.json";cmp studies/4888/out/reference.json "$w/wide.json";python studies/4892/reference.py > "$w/select.json";cmp studies/4892/out/reference.json "$w/select.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4794 4795 4854 4877 4884 4886 4891;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4891/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4893/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4893 '^TestPostgresIVFListRank4893$' producer_guard235_test.go owner_helpers1467_test.go studies/4893/out
