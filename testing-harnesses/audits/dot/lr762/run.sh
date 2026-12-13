#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr762/run.exit ]||exit 0
test "$(cat lr760/run.exit)" = 0
test "$(cat ma2602/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
export LR762_INPUT="$PWD/lr762/tmp/cmake.tar"
trap 'rm -f -- "$LR762_INPUT"; rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/lr762/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr762/src/;done
test "$(git hash-object ma2602/src/zeros3.go)" = "$(cat ma2602/raw/engine.blob)"
python3 lr762/generate.py ma2602/src/zeros3.go
cp lr762/lr762_test.go lr762/src/
gofmt -w lr762/src/{zeros3,lr762_test,lr762_pipeline_test}.go
gzip -dc lr735/fixture/cmake-4.3.6.tar.gz >"$LR762_INPUT"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr762/src/{zeros3,lr762_test,lr762_pipeline_test}.go lr735/raw/archives.sha256);$GOMAXPROCS"
cd lr762/src
run_phase signed ../raw/signed.log go test -short -v -run '^TestLR762SignedSingleScan$' -count=1 -timeout=210s
test "$(grep -c 'LR762 mode=' ../raw/signed.log)" = 18
printf '0\n' >../run.exit
