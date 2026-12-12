#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2470/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2470/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
test "$(git hash-object "$base/zeros3.go")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
test "$(cat ma2462/run.exit)" = 0
test "$(cat ma2469/run.exit)" = 0
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2470/src/; done
rm -f ma2470/src/zeros3.go
cp "$base/zeros3.go" ma2470/src/
patch --batch --fuzz=0 -d ma2470/src -p1 <ma2461/df87-preview-typed-bounded-heap.patch
patch --batch --fuzz=0 -d ma2470/src -p1 <ma2466/df87-preview-flatten-plan-groups.patch
(cd ma2470/src; git hash-object zeros3.go; sha256sum zeros3.go) >ma2470/raw/candidate.hashes
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2470/src/zeros3.go || [[ $? == 1 ]]) >ma2470/df87-preview-verify-planner-bundle.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2470/df87-preview-verify-planner-bundle.patch
cmp "$tmp/zeros3.go" ma2470/src/zeros3.go
cd ma2470/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(DF87WholePlanCoversEveryReference|DF87WholeLogicalDamageEqualsIncumbent|DF87WholeDamageAfterScanEqualsIncumbent|DF87BodiesEqualIncumbent|P4DeepVerifyParallelEqualsSerial|RepSnapshotRetainsRepresentation)$' -count=1 -timeout=200s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 6
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF87WholePlanCoversEveryReference|DF87WholeDamageAfterScanEqualsIncumbent|P4DeepVerifyParallelEqualsSerial)$' -count=1 -timeout=215s
test "$(grep -c '^--- PASS:' ../raw/race.log)" = 3
printf '0\n' >../run.exit
