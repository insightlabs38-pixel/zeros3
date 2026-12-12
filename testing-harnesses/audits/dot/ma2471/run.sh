#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2471/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2471/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
if [ ! -s "$base/zeros3_df87_test.go" ]; then
 python3 run-tools/restore-pinned-root.py ma2452/root-manifest.json "$base"
fi
test "$(git hash-object "$base/zeros3.go")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
test "$(git hash-object "$base/zeros3_df87_test.go")" = 0fef08f529373fc581c89e74a506a94ccadacca6
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2471/src/; done
rm -f ma2471/src/zeros3.go
cp "$base/zeros3.go" ma2471/src/
python3 lr736/generate.py "$base/zeros3.go" ma2471/tmp/plan.go
python3 ma2465/generate.py ma2471/tmp/plan.go
python3 ma2471/install.py ma2471/src/zeros3.go ma2471/tmp/plan.go
gofmt -w ma2471/src/zeros3.go
(cd ma2471/src; git hash-object zeros3.go; sha256sum zeros3.go) >ma2471/raw/candidate.hashes
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2471/src/zeros3.go || [[ $? == 1 ]]) >ma2471/df87-preview-distinct-read-plan.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2471/df87-preview-distinct-read-plan.patch
cmp "$tmp/zeros3.go" ma2471/src/zeros3.go
cd ma2471/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(DF87WholePlanCoversEveryReference|DF87WholeLogicalDamageEqualsIncumbent|DF87WholeDamageAfterScanEqualsIncumbent|DF87BodiesEqualIncumbent|P4DeepVerifyParallelEqualsSerial)$' -count=1 -timeout=185s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 5
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF87WholePlanCoversEveryReference|P4DeepVerifyParallelEqualsSerial)$' -count=1 -timeout=190s
test "$(grep -c '^--- PASS:' ../raw/race.log)" = 2
printf '0\n' >../run.exit
