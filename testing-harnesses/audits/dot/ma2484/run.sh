#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2484/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2484/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
test "$(git hash-object "$base/zeros3_df87_test.go")" = 0fef08f529373fc581c89e74a506a94ccadacca6
if [ ! -s ma2478/tmp/exact-preview.go ];then bash ma2478/run.sh;fi
test "$(git hash-object ma2478/tmp/exact-preview.go)" = bd00a1b7e54c63f347d2d1427cdc979eb1b2876b
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2484/src/; done
rm -f ma2484/src/zeros3.go
cp ma2478/tmp/exact-preview.go ma2484/src/zeros3.go
cp ma2484/ma2484_test.go ma2484/src/
python3 ma2484/clean.py ma2484/src/zeros3.go
gofmt -w ma2484/src/{zeros3,ma2484_test}.go
(cd ma2484/src; git hash-object zeros3.go; sha256sum zeros3.go)>ma2484/raw/candidate.hashes
(diff -u --label a/zeros3.go --label b/zeros3.go ma2478/tmp/exact-preview.go ma2484/src/zeros3.go || [[ $? == 1 ]]) >ma2484/df87-preview-trivial-verdict-retention.patch
cp ma2478/tmp/exact-preview.go "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2484/df87-preview-trivial-verdict-retention.patch
cmp "$tmp/zeros3.go" ma2484/src/zeros3.go
cd ma2484/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go ma2484_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2484CleanMixedRootProof|MA2484RetainedVerdictKinds|P4DeepVerifyParallelEqualsSerial|P3_DeepVerifyFindsCorruptionInjectedMidScan|P3_DeepVerifyFindsCorruptionBetweenPasses|DF87WholeLogicalDamageEqualsIncumbent|DF87WholeDamageAfterScanEqualsIncumbent)$' -count=1 -timeout=215s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 7
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2484CleanMixedRootProof|P4DeepVerifyParallelEqualsSerial|P3_DeepVerifyFindsCorruptionBetweenPasses)$' -count=1 -timeout=220s
test "$(grep -c '^--- PASS:' ../raw/race.log)" = 3
printf '0\n' >../run.exit
