#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ "$(df -Pk . | tail -1 | tr -s " " | cut -d" " -f4)" -lt 2100000 ];then
 find "$d/cache" -regextype posix-extended -type f -regex '.*/[a-f0-9]{2}/[a-f0-9]{64}-d' -size +28M -mmin +12 -print -delete >>ma953/raw/recomputable-cache-reclamation.txt
fi
if [ -f ma1123/run.exit ] && [ "$(cat ma1123/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1123/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1116/run.exit)" = 0
grep -q "^--- PASS: TestMA1116ServingCompact " ma1116/raw/race.log
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1123/tmp"
cp ma879/pristine/*_test.go ma1123/src/
cp df6566/pristine/{go.mod,*_test.go} ma1123/src/
cp ma1123/receipt_test.go ma1123/src/ma1123_test.go
python3 ma1123/generate.py
gofmt -w ma1123/src/{zeros3,ma1123_test}.go
sha256sum ma863/data/{wide_plain,wide_snappy}.parquet ma1095/fixture/v2-brotli.parquet >ma1123/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1123/src/*.go ma1123/raw/input-pins.txt)"
cd ma1123/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1123ReuseProjected$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1123ReuseProjected$' -count=1 -timeout=195s
