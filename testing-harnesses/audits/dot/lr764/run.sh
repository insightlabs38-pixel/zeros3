#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr764/run.exit ]||exit 0
base=ma2601/original/zeros3.go
test "$(git hash-object "$base")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
python3 lr764/generate.py "$base" lr764/tmp/scanner.go
cp lr764/unroll_test.go lr764/tmp/
gofmt -w lr764/tmp/*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr764/tmp/*.go lr735/raw/archives.sha256);$GOMAXPROCS"
run_phase exact lr764/raw/exact.log go test -v -run '^TestLR764ExactState$' -count=1 -timeout=120s lr764/tmp/*.go
for id in cmake-4.3.6 curl-8.24.0;do
 LR764_FIXTURE="$PWD/lr735/fixture/$id.tar.gz" run_phase "$id" "lr764/raw/$id.log" go test -v -run '^TestLR764Archives$' -count=1 -timeout=150s lr764/tmp/*.go
 test "$(grep -c 'LR764 rep=' "lr764/raw/$id.log")" = 36
done
printf '0\n' >lr764/run.exit
