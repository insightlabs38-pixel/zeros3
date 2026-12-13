#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2486/run.exit ] || exit 0
for id in 2470 2483 2484;do test "$(cat ma$id/run.exit)" = 0;done
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2486/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
src=ma2478/tmp/exact-preview.go
if [ ! -s "$src" ];then bash ma2478/run.sh;fi
test "$(git hash-object "$src")" = bd00a1b7e54c63f347d2d1427cdc979eb1b2876b
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2486/src/; done
rm -f ma2486/src/zeros3.go
cp "$src" ma2486/src/zeros3.go
cp ma2483/ma2483_test.go ma2484/ma2484_test.go ma2486/src/
for f in ma2470/df87-preview-verify-planner-bundle.patch ma2483/df87-preview-inline-empty-prefetch.patch ma2484/df87-preview-trivial-verdict-retention.patch;do
 patch --batch --fuzz=0 -d ma2486/src -p1 <"$f"
done
(cd ma2486/src; git hash-object zeros3.go; sha256sum zeros3.go)>ma2486/raw/candidate.hashes
(diff -u --label a/zeros3.go --label b/zeros3.go "$src" ma2486/src/zeros3.go || [[ $? == 1 ]]) >ma2486/df87-preview-proof-memory-and-warm-fill.patch
cp "$src" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2486/df87-preview-proof-memory-and-warm-fill.patch
cmp "$tmp/zeros3.go" ma2486/src/zeros3.go
cd ma2486/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go ma2483_test.go ma2484_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2483CleanWarmAndColdPrefetch|MA2484CleanMixedRootProof|MA2484RetainedVerdictKinds|DF87WholePlanCoversEveryReference|DF87WholeLogicalDamageEqualsIncumbent|DF87WholeDamageAfterScanEqualsIncumbent|P3_DeepVerifyFindsCorruptionBetweenPasses|DF80DemandSlots|P4DeepVerifyParallelEqualsSerial)$' -count=1 -timeout=220s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 9
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2483CleanWarmAndColdPrefetch|MA2484CleanMixedRootProof|P4DeepVerifyParallelEqualsSerial)$' -count=1 -timeout=225s
test "$(grep -c '^--- PASS:' ../raw/race.log)" = 3
printf '0\n' >../run.exit
