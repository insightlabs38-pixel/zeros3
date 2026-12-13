#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr758/run.exit ]||exit 0
test "$(cat lr757/run.exit)" = 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=4 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
python3 lr758/extract.py "$base" lr758/tmp/scanner.go
cp lr757/gear_test.go lr758/stream_test.go lr758/tmp/
gofmt -w lr758/tmp/stream_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr758/tmp/*.go lr735/raw/archives.sha256);$GOMAXPROCS"
run_phase edge lr758/raw/edge.log go test -v -race -run '^TestLR758Edge$' -count=1 -timeout=120s lr758/tmp/*.go
for id in cmake-4.3.6 curl-8.24.0;do
 f="$PWD/lr735/fixture/$id.tar.gz"
 plain="$PWD/lr758/tmp/$id.tar"
 trap 'rm -f -- "$plain"' EXIT
 gzip -dc "$f" >"$plain"
 LR758_MODE=plain LR758_FIXTURE="$plain" run_phase "$id-plain" "lr758/raw/$id-plain.log" go test -v -run '^TestLR758File$' -count=1 -timeout=150s lr758/tmp/*.go
 rm -f -- "$plain"; trap - EXIT
 LR758_MODE=gzip LR758_FIXTURE="$f" run_phase "$id-gzip" "lr758/raw/$id-gzip.log" go test -v -run '^TestLR758File$' -count=1 -timeout=150s lr758/tmp/*.go
done
printf '0\n' >lr758/run.exit
