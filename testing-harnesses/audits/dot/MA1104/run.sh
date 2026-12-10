#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1104/run.exit ] && [ "$(cat ma1104/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1104/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1103/run.exit)" = 0
sha256sum -c ma1102/raw/cold-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1104/tmp"
cp ma879/pristine/*_test.go ma1104/src/
cp df6566/pristine/{go.mod,*_test.go} ma1104/src/
cp ma1104/receipt_test.go ma1104/src/ma1104_test.go
key="$(sha256sum ma1103/src/zeros3.go ma1104/generate.py)"
if [ ! -f ma1104/src/zeros3.go ] || [ ! -f ma1104/raw/source.key ] || [ "$(cat ma1104/raw/source.key)" != "$key" ];then
 python3 ma1104/generate.py
 gofmt -w ma1104/src/zeros3.go
 cp ma1104/src/zeros3.go ma1104/tmp/before.go
 (cd ma1104/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=115s)>ma1104/raw/stamp.log 2>&1
 for f in ma1104/src/zeros3.go ma1104/tmp/before.go;do sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
 cmp ma1104/{src/zeros3,tmp/before}.nostamp
 printf '%s\n' "$key" >ma1104/raw/source.key
fi
gofmt -w ma1104/src/ma1104_test.go
cp ma1102/raw/cold-pins.txt ma1104/raw/input-pins.txt
diff -u --label a/zeros3.go --label b/zeros3.go ma1103/src/zeros3.go ma1104/src/zeros3.go >ma1104/parquet-repeat-admission.patch || [ "$?" = 1 ]
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1104/src/*.go ma1104/raw/input-pins.txt)"
cd ma1104/src
pat='^Test(MA1104CleanAdmission|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=160s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=190s
