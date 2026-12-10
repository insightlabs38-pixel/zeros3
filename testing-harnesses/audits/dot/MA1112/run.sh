#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1112/run.exit ] && [ "$(cat ma1112/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1112/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1108/run.exit)" = 0
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1112/tmp"
cp ma879/pristine/*_test.go ma1112/src/
cp df6566/pristine/{go.mod,*_test.go} ma1112/src/
cp ma1112/receipt_test.go ma1112/src/ma1112_test.go
key="$(sha256sum df6566/pristine/zeros3.go ma866/df63-sst-range-parse-once.patch ma1112/generate.py)"
if [ ! -f ma1112/src/zeros3.go ] || [ ! -f ma1112/raw/source.key ] || [ "$(cat ma1112/raw/source.key)" != "$key" ];then
 python3 ma1112/generate.py >ma1112/raw/rebase.log 2>&1
 gofmt -w ma1112/src/zeros3.go
 cp ma1112/src/zeros3.go ma1112/tmp/before.go
 (cd ma1112/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1112/raw/stamp.log 2>&1
 for f in ma1112/src/zeros3.go ma1112/tmp/before.go;do sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
 cmp ma1112/{src/zeros3,tmp/before}.nostamp
 printf '%s\n' "$key" >ma1112/raw/source.key
fi
gofmt -w ma1112/src/ma1112_test.go
sha256sum ma866/data/{wide_plain,wide_snappy,rocksdb_lz4hc_small}.sst >ma1112/raw/input-pins.txt
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1112/src/zeros3.go >ma1112/sst-typed-serving-cache.patch || [ "$?" = 1 ]
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1112/src/*.go ma1112/raw/input-pins.txt)"
cd ma1112/src
pat='^Test(MA1112SSTServingMemo|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=155s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=185s
