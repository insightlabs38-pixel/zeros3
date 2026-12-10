#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr416/run.exit ] && [ "$(cat lr416/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/lr416/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat lr415/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr416/tmp"
cp ma879/pristine/*_test.go lr416/src/
cp df6566/pristine/{go.mod,*_test.go} lr416/src/
cp lr416/receipt_test.go lr416/src/lr416_test.go
python3 lr416/generate.py >lr416/raw/rebase.log 2>&1
gofmt -w lr416/src/{zeros3,lr416_test}.go
sha256sum ma866/data/{wide_plain,wide_snappy,rocksdb_lz4hc_small}.sst >lr416/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum lr416/src/*.go lr416/raw/input-pins.txt)"
cd lr416/src
run_phase native ../raw/native.log go test -short -v -run '^TestLR416SSTTypedHotRanges$' -count=1 -timeout=180s
