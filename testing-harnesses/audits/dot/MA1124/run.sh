#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1124/run.exit ] && [ "$(cat ma1124/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1124/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1122/run.exit)" = 0
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1124/tmp"
cp ma879/pristine/*_test.go ma1124/src/
cp df6566/pristine/{go.mod,*_test.go} ma1124/src/
cp ma1124/receipt_test.go ma1124/src/ma1124_test.go
key="$(sha256sum ma1106/src/zeros3.go ma1124/generate.py)"
if [ ! -f ma1124/src/zeros3.go ] || [ ! -f ma1124/raw/source.key ] || [ "$(cat ma1124/raw/source.key)" != "$key" ];then
 python3 ma1124/generate.py >ma1124/raw/rebase.log 2>&1
 gofmt -w ma1124/src/zeros3.go
 cp ma1124/src/zeros3.go ma1124/tmp/before.go
 (cd ma1124/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1124/raw/stamp.log 2>&1
 for f in ma1124/src/zeros3.go ma1124/tmp/before.go;do sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
 cmp ma1124/{src/zeros3,tmp/before}.nostamp
 printf '%s\n' "$key" >ma1124/raw/source.key
fi
gofmt -w ma1124/src/ma1124_test.go
cp ma1122/raw/input-pins.txt ma1124/raw/input-pins.txt
sha256sum -c ma1124/raw/input-pins.txt
diff -u --label a/zeros3.go --label b/zeros3.go ma1106/src/zeros3.go ma1124/src/zeros3.go >ma1124/parquet-single-column-after-ma1106.patch || [ "$?" = 1 ]
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1124/src/*.go ma1124/raw/input-pins.txt)"
cd ma1124/src
pat='^Test(MA1124PageColumnServing|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=155s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=185s
