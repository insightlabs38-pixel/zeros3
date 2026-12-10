#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1101/run.exit ] && [ "$(cat ma1101/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1101/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1099/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1101/tmp"
cp ma879/pristine/*_test.go ma1101/src/
cp df6566/pristine/{go.mod,*_test.go} ma1101/src/
cp ma1101/receipt_test.go ma1101/src/ma1101_test.go
cp ma1101/{charge_test,compact_test,support_test}.go ma1101/src/
cp ma1099/src/zeros3.go ma1101/src/
gofmt -w ma1101/src/{zeros3,ma1101_test,charge_test,compact_test,support_test}.go
sha256sum ma863/data/{wide_plain,wide_snappy,pa_rg500}.parquet ma1089/fixtures/wide-v2-snappy.parquet ma1095/fixture/v2-brotli.parquet >ma1101/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1101/src/*.go ma1101/raw/input-pins.txt)"
cd ma1101/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1101ExplicitLayouts$' -count=1 -timeout=190s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1101ExplicitLayouts$' -count=1 -timeout=205s
