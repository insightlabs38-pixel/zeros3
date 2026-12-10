#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ "$(df -Pk . | tail -1 | tr -s " " | cut -d" " -f4)" -lt 2100000 ];then
 find "$d/cache" -regextype posix-extended -type f -regex '.*/[a-f0-9]{2}/[a-f0-9]{64}-d' -size +28M -mmin +12 -print -delete >>ma953/raw/recomputable-cache-reclamation.txt
fi
if [ -f ma1121/run.exit ] && [ "$(cat ma1121/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1121/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1106/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1121/tmp"
cp ma879/pristine/*_test.go ma1121/src/
cp df6566/pristine/{go.mod,*_test.go} ma1121/src/
cp ma1121/receipt_test.go ma1121/src/ma1121_test.go
python3 ma1121/generate.py
gofmt -w ma1121/src/{zeros3,ma1121_test}.go
sha256sum ma1106/src/testdata/p7/{pa_brotli_q6,pa_lz4_raw}.parquet ma1095/fixture/v2-brotli.parquet >ma1121/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1121/src/*.go ma1121/raw/input-pins.txt)"
cd ma1121/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1121HardSinglePage$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1121HardSinglePage$' -count=1 -timeout=195s
