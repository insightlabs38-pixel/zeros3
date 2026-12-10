#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1106/run.exit ] && [ "$(cat ma1106/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1106/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
for p in ma1095 ma1103;do test "$(cat "$p/run.exit")" = 0;done
sha256sum -c ma1095/raw/input-pins.txt
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1106/tmp"
cp ma879/pristine/*_test.go ma1106/src/
cp df6566/pristine/{go.mod,*_test.go} ma1106/src/
cp ma1095/receipt_test.go ma1106/src/ma1095_test.go
cp ma1103/receipt_test.go ma1106/src/ma1103_test.go
cp ma1095/fixture/v2-brotli.parquet ma1106/fixture/
mkdir -p ma1106/src/testdata/p7
cp ma863/source/testdata/p7/{pa_brotli,pa_brotli_q6,pa_lz4_raw}.parquet ma1106/src/testdata/p7/
key="$(sha256sum ma1095/src/zeros3.go ma1103/compact-cache-after-ma1085.patch ma1106/generate.py)"
if [ ! -f ma1106/src/zeros3.go ] || [ ! -f ma1106/raw/source.key ] || [ "$(cat ma1106/raw/source.key)" != "$key" ];then
 python3 ma1106/generate.py >ma1106/raw/rebase.log 2>&1
 gofmt -w ma1106/src/zeros3.go
 cp ma1106/src/zeros3.go ma1106/tmp/before.go
 (cd ma1106/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1106/raw/stamp.log 2>&1
 for f in ma1106/src/zeros3.go ma1106/tmp/before.go;do sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
 cmp ma1106/{src/zeros3,tmp/before}.nostamp
 printf '%s\n' "$key" >ma1106/raw/source.key
fi
sha256sum ma863/data/{wide_plain,wide_snappy}.parquet ma1095/fixture/v2-brotli.parquet ma1106/src/testdata/p7/*.parquet >ma1106/raw/input-pins.txt
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1106/src/zeros3.go >ma1106/compact-parquet-portfolio.patch || [ "$?" = 1 ]
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1106/src/*.go ma1106/raw/input-pins.txt)"
cd ma1106/src
pat='^Test(MA1095BrotliV2|MA1103(ExplicitLayouts|ServingCompact)|RepParquetParallelReplayIsExact|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=200s
