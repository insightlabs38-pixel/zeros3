#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr410/run.exit ] && [ "$(cat lr410/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/lr410/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1085/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr410/tmp"
cp ma879/pristine/*_test.go lr410/src/
cp df6566/pristine/{go.mod,*_test.go} lr410/src/
cp ma1085/src/zeros3.go lr410/src/
cp lr410/receipt_test.go lr410/src/lr410_test.go
gofmt -w lr410/src/lr410_test.go
sha256sum ma863/data/{wide_plain,wide_snappy,pa_rg500}.parquet ma863/source/testdata/p7/{pa_brotli_q6,pa_lz4_raw}.parquet ma1089/fixtures/wide-v2-snappy.parquet ma1080/fixtures/datapage_v2.snappy.parquet >lr410/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum lr410/src/*.go lr410/raw/input-pins.txt)"
cd lr410/src
run_phase native ../raw/native.log go test -short -v -run '^TestLR410(NativeTypedReuse|AliasAccounting)$' -count=1 -timeout=180s
