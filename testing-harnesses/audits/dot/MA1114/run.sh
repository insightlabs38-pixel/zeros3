#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1114/run.exit ] && [ "$(cat ma1114/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1114/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat lr416/run.exit)" = 0
test "$(cat lr417/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1114/tmp"
cp ma879/pristine/*_test.go ma1114/src/
cp df6566/pristine/{go.mod,*_test.go} ma1114/src/
cp ma1114/receipt_test.go ma1114/src/ma1114_test.go
cp ma1114/{charge_test,compact_test}.go ma1114/src/
python3 ma1114/generate.py
gofmt -w ma1114/src/{zeros3,ma1114_test,charge_test,compact_test}.go
sha256sum ma866/data/{wide_plain,wide_snappy,rocksdb_lz4hc_small}.sst >ma1114/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1114/src/*.go ma1114/raw/input-pins.txt)"
cd ma1114/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1114SSTSignedPrepared$' -count=1 -timeout=160s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1114SSTSignedPrepared$' -count=1 -timeout=185s
