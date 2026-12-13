#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr763/run.exit ]||exit 0
test "$(cat lr762/run.exit)" = 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
export LR762_INPUT="$PWD/lr763/tmp/curl.tar"
trap 'rm -f -- "$LR762_INPUT"' EXIT
gzip -dc lr735/fixture/curl-8.24.0.tar.gz >"$LR762_INPUT"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr762/src/{zeros3,lr762_test,lr762_pipeline_test}.go lr735/raw/archives.sha256);$GOMAXPROCS;curl-8.24.0"
cd lr762/src
run_phase signed ../..//lr763/raw/signed.log go test -short -v -run '^TestLR762SignedSingleScan$' -count=1 -timeout=210s
test "$(grep -c 'LR762 mode=' ../../lr763/raw/signed.log)" = 18
printf '0\n' >../../lr763/run.exit
