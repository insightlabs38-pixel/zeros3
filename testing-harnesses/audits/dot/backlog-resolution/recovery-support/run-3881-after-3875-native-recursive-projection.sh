#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3881/out/qualification.exit;then exit 0;fi
test "$(cat studies/3875/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/tree3881.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3875/out/candidate.patch)
blob=f4a9a42348111e7b93d7c40b826887b4f3df81ac;test "$(git hash-object "$w/zeros3.go")" = "$blob"
mkdir -p "$base/zs-workset3718";python -I studies/3718/producer.py "$base" > "$base/zs-workset3718/reproduced.json";cmp studies/3718/out/fixture.json "$base/zs-workset3718/reproduced.json";cmp studies/3718/out/manifest.json "$base/zs-workset3718/manifest.json"
python studies/3881/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3881/native.patch)" = b89815381b60e88d9cc0153da7fb474433ac2629
cmp studies/3881/large_holdout_test.go studies/3875/regression_test.go;cmp studies/3881/stock_oracle_test.go studies/3875/stock_oracle_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3881 '^TestBacklogNative(RecursiveProjection3881|DirectWorkset3847|ProjectAPI3864|ProjectLifecycle3864)$' producer_guard235_test.go owner_helpers1467_test.go studies/3881/out
