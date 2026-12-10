#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr413/run.exit ] && [ "$(cat lr413/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/lr413/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1085/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr413/tmp"
cp ma879/pristine/*_test.go lr413/src/
cp df6566/pristine/{go.mod,*_test.go} lr413/src/
cp ma1085/src/zeros3.go lr413/src/
cp lr413/receipt_test.go lr413/src/lr413_test.go
cp lr413/charge_test.go lr413/src/
gofmt -w lr413/src/{lr413_test,charge_test}.go
sha256sum ma863/data/{wide_plain,wide_snappy,pa_rg500}.parquet ma863/source/testdata/p7/pa_brotli_q6.parquet ma1089/fixtures/wide-v2-snappy.parquet ma1095/fixture/v2-brotli.parquet >lr413/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum lr413/src/*.go lr413/raw/input-pins.txt)"
cd lr413/src
run_phase native ../raw/native.log go test -short -v -run '^TestLR413Footprint$' -count=1 -timeout=160s
