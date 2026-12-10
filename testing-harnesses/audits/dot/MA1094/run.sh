#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1094/run.exit ] && [ "$(cat ma1094/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1094/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1094/tmp"
cp ma879/pristine/*_test.go ma1094/src/
cp df6566/pristine/{go.mod,*_test.go} ma1094/src/
cp ma1094/receipt_test.go ma1094/src/ma1094_test.go
mkdir -p ma1094/src/testdata/p7
cp ma863/source/testdata/p7/{pa_brotli,pa_brotli_q6,pa_lz4_raw}.parquet ma1094/src/testdata/p7/
python3 ma1094/generate.py
gofmt -w ma1094/src/{zeros3,ma1094_test}.go
sha256sum ma1094/src/testdata/p7/*.parquet >ma1094/raw/input-pins.txt
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1094/src/zeros3.go >ma1094/bounded-brotli-output.patch || [ "$?" = 1 ]
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1094/src/*.go ma1094/raw/input-pins.txt)"
cd ma1094/src
pat='^Test(MA1094SignedPacked|RepParquetParallelReplayIsExact)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=140s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=175s
