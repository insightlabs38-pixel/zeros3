#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3317/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3306/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p ma3317/{src,tmp,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1900000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3317/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3317/src/;done
python3 ma3317/generate.py "$owner" ma3317/src/zeros3.go
cp ma3317/ma3317_test.go ma3317/src/audit_transfer_scratch_test.go
cd ma3317/src
gofmt -w zeros3.go audit_transfer_scratch_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../run.sh zeros3.go audit_transfer_scratch_test.go);$GOMAXPROCS"
targets='^(TestMA3317SignedTransferScratch|TestDF99AuthorityBatch(Equivalent|PartialFailure|LostReply)|TestDF99AuthorityPartitionMixed)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=260s
run_phase race ../raw/race.log env MA3317_SHORT_LANE=1 go test -short -race -v -run "$targets" -count=1 -timeout=340s
test "$(grep -c 'MA3317 exact' ../raw/focus.log)" = 15
test "$(grep -c 'MA3317 exact' ../raw/race.log)" = 5
printf '0\n' >../run.exit
