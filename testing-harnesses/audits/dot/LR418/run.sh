#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr418/run.exit ] && [ "$(cat lr418/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/lr418/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1103/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr418/tmp"
cp ma879/pristine/*_test.go lr418/src/
cp df6566/pristine/{go.mod,*_test.go} lr418/src/
cp ma1103/src/zeros3.go lr418/src/
cp lr418/receipt_test.go lr418/src/lr418_test.go
gofmt -w lr418/src/lr418_test.go
sha256sum ma863/data/{wide_plain,wide_snappy}.parquet ma866/data/wide_snappy.sst ma1095/fixture/v2-brotli.parquet ma1080/fixtures/datapage_v2.snappy.parquet ma808/inputs/libarchive.tar.gz >lr418/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum lr418/src/*.go lr418/raw/input-pins.txt)"
cd lr418/src
run_phase native ../raw/native.log go test -short -v -run '^TestLR418ParsedWrapperCharge$' -count=1 -timeout=175s
