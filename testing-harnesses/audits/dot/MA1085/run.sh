#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1085/run.exit ] && [ "$(cat ma1085/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1085/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
test "$(cat ma1081/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1085/tmp"
cp ma879/pristine/*_test.go ma1085/src/
cp df6566/pristine/{go.mod,*_test.go} ma1085/src/
cp ma1081/receipt_test.go ma1085/src/ma1081_test.go
cp ma1085/receipt_test.go ma1085/src/ma1085_test.go
mkdir -p ma1085/src/testdata/p7
cp ma863/source/testdata/p7/{pa_brotli,pa_brotli_q6,pa_lz4_raw}.parquet ma1085/src/testdata/p7/
key="$(sha256sum ma1081/src/zeros3.go ma863/df63-parquet-range-and-expansion.patch ma1085/generate.py)"
if [ ! -f ma1085/src/zeros3.go ] || [ ! -f ma1085/raw/source.key ] || [ "$(cat ma1085/raw/source.key)" != "$key" ];then
 python3 ma1085/generate.py >ma1085/raw/rebase.log 2>&1
 gofmt -w ma1085/src/zeros3.go
 cp ma1085/src/zeros3.go ma1085/tmp/source-before.go
 (cd ma1085/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=105s)>ma1085/raw/stamp.log 2>&1
 for f in ma1085/tmp/source-before.go ma1085/src/zeros3.go;do sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
 cmp ma1085/tmp/source-before.nostamp ma1085/src/zeros3.nostamp
 printf '%s\n' "$key">ma1085/raw/source.key
fi
gofmt -w ma1085/src/{ma1081,ma1085}_test.go
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1085/src/zeros3.go >ma1085/typed-parquet-replay.patch || [ "$?" = 1 ]
sha256sum ma863/data/{wide_plain,wide_snappy}.parquet ma863/source/testdata/p7/pa_lz4_raw.parquet ma1080/fixtures/datapage_v2.snappy.parquet >ma1085/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1085/src/*.go ma1085/src/testdata/p7/*.parquet ma1085/raw/input-pins.txt)"
cd ma1085/src
pat='^Test(MA1085TypedNative|MA1081Groups|RepParquetParallelReplayIsExact|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "^Test(MA1085TypedNative|MA1081Groups)$" -count=1 -timeout=160s
run_phase contracts ../raw/contracts.log go test -short -v -run "^Test(RepParquetParallelReplayIsExact|DF45ProducerIdentity)$" -count=1 -timeout=100s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=200s
