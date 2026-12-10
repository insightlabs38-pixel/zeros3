#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr415/run.exit ] && [ "$(cat lr415/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/lr415/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr415/tmp"
cp ma879/pristine/*_test.go lr415/src/
cp df6566/pristine/{go.mod,*_test.go} lr415/src/
cp lr415/receipt_test.go lr415/src/lr415_test.go
python3 lr415/generate.py >lr415/raw/rebase.log 2>&1
gofmt -w lr415/src/{zeros3,lr415_test}.go
sha256sum ma866/data/{wide_plain,wide_snappy,rocksdb_lz4hc_small}.sst >lr415/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum lr415/src/*.go lr415/raw/input-pins.txt)"
cd lr415/src
run_phase native ../raw/native.log go test -short -v -run '^TestLR415SSTTypedHotRanges$' -count=1 -timeout=180s
