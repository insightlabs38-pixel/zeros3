#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr759/run.exit ]||exit 0
test "$(cat lr757/run.exit)" = 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=4 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
python3 lr758/extract.py "$base" lr759/tmp/scanner.go
cp lr757/gear_test.go lr758/stream_test.go lr759/pipeline_test.go lr759/tmp/
python3 lr759/generate.py
gofmt -w lr759/tmp/pipeline{,_file}_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr759/tmp/*.go lr735/raw/archives.sha256);$GOMAXPROCS"
run_phase edge lr759/raw/edge.log go test -v -race -run '^TestLR759PipelineEdge$' -count=1 -timeout=120s lr759/tmp/*.go
for id in cmake-4.3.6 curl-8.24.0;do
 f="$PWD/lr735/fixture/$id.tar.gz"
 plain="$PWD/lr759/tmp/$id.tar"
 trap 'rm -f -- "$plain"' EXIT
 gzip -dc "$f" >"$plain"
 LR759_MODE=plain LR759_FIXTURE="$plain" run_phase "$id-plain" "lr759/raw/$id-plain.log" go test -v -run '^TestLR759File$' -count=1 -timeout=150s lr759/tmp/*.go
 rm -f -- "$plain"; trap - EXIT
 LR759_MODE=gzip LR759_FIXTURE="$f" run_phase "$id-gzip" "lr759/raw/$id-gzip.log" go test -v -run '^TestLR759File$' -count=1 -timeout=150s lr759/tmp/*.go
done
printf '0\n' >lr759/run.exit
