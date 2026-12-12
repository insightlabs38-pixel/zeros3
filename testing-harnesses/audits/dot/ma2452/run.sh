#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2452/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2452/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
if [ ! -s "$base/zeros3_df87_test.go" ]; then
 python3 run-tools/restore-pinned-root.py ma2452/root-manifest.json "$base"
fi
test "$(git hash-object "$base/zeros3.go")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
test "$(git hash-object "$base/zeros3_df87_test.go")" = 0fef08f529373fc581c89e74a506a94ccadacca6
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2452/src/; done
rm -f ma2452/src/zeros3.go
cp "$base/zeros3.go" ma2452/src/
cp ma2452/ma2452_test.go ma2452/src/
python3 ma2452/generate.py ma2452/src/zeros3.go ma2452/src/stock_rep_jobs_test.go
gofmt -w ma2452/src/{zeros3,stock_rep_jobs_test,ma2452_test}.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2452/src/zeros3.go || [[ $? == 1 ]]) >ma2452/df87-preview-representation-job-intersection.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2452/df87-preview-representation-job-intersection.patch
cmp "$tmp/zeros3.go" ma2452/src/zeros3.go
cd ma2452/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go stock_rep_jobs_test.go ma2452_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2452RepresentationJobReportIdentity|P4DeepVerifyParallelEqualsSerial|RepSnapshotRetainsRepresentation|RepSmokeSQLiteRoundTrip|DF82GraphRepresentationRoots|DF87WholePlanCoversEveryReference)$' -count=1 -timeout=195s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2452RepresentationJobReportIdentity|P4DeepVerifyParallelEqualsSerial|RepSnapshotRetainsRepresentation)$' -count=1 -timeout=200s
printf '0\n' >../run.exit
