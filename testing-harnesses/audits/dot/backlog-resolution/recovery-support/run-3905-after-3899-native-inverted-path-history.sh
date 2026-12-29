#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3905/out/qualification.exit;then exit 0;fi
test "$(cat studies/3899/out/qualification.exit)" = 0
test "$(cat studies/3900/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/history3905.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3899/out/candidate.patch)
blob=4cf62e62174d1db8d8ca5eeec5766de0ca548a3d;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python -I studies/3718/producer.py "$base" >"$base/zs-workset3718/reproduced.json";cmp studies/3718/out/fixture.json "$base/zs-workset3718/reproduced.json";cmp studies/3718/out/manifest.json "$base/zs-workset3718/manifest.json"
python studies/3905/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3905/native.patch)" = 6ae15fc9778eb08f0074fa0d4f3337f8880e9ffa
cmp studies/3905/stock_oracle_test.go studies/3899/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3905 '^TestBacklogNative(WidePathHistory3905|PathHistoryAPI3899)$' producer_guard235_test.go owner_helpers1467_test.go studies/3905/out
