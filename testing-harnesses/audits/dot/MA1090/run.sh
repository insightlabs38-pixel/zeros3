#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1090/run.exit ] && [ "$(cat ma1090/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1090/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1090/tmp"
cp ma879/pristine/*_test.go ma1090/src/
cp df6566/pristine/{go.mod,*_test.go} ma1090/src/
cp ma1090/receipt_test.go ma1090/src/ma1090_test.go
python3 ma1090/generate.py
gofmt -w ma1090/src/{zeros3,ma1090_test}.go
sha256sum ma863/source/testdata/p7/{pa_brotli_q6,pa_lz4_raw}.parquet ma863/data/{wide_plain,wide_snappy}.parquet >ma1090/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1090/src/*.go ma1090/raw/input-pins.txt)"
cd ma1090/src
run_phase native ../raw/native.log go test -short -v -run '^TestMA1090(CutterStateExact|NativeEncode)$' -count=1 -timeout=200s
