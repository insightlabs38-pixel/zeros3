#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ "$(df -Pk . | tail -1 | tr -s " " | cut -d" " -f4)" -lt 2100000 ];then
 find "$d/cache" -regextype posix-extended -type f -regex '.*/[a-f0-9]{2}/[a-f0-9]{64}-d' -size +28M -mmin +12 -print -delete >>ma953/raw/recomputable-cache-reclamation.txt
fi
if [ -f ma1122/run.exit ] && [ "$(cat ma1122/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1122/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1106/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1122/tmp"
cp ma879/pristine/*_test.go ma1122/src/
cp df6566/pristine/{go.mod,*_test.go} ma1122/src/
cp ma1122/receipt_test.go ma1122/src/ma1122_test.go
python3 ma1122/generate.py
gofmt -w ma1122/src/{zeros3,ma1122_test}.go
if [ ! -s ma1122/raw/input-pins.txt ]; then
  wheel=ma1089/wheel/pyarrow-22.0.0-cp312-cp312-manylinux_2_28_x86_64.whl
  sha256sum "$wheel" > ma1122/raw/wheel-pin.txt
  pkg="$(mktemp -d "$PWD/ma1122/tmp/arrow.XXXXXX")"
  python3 -m zipfile -e "$wheel" "$pkg"
  PYTHONPATH="$pkg" python3 ma1122/make_fixtures.py >ma1122/raw/generator.log 2>&1
  rm -rf -- "$pkg"
  sha256sum ma1122/fixtures/*.parquet >ma1122/raw/input-pins.txt
fi
sha256sum -c ma1122/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1122/src/*.go ma1122/raw/input-pins.txt)"
cd ma1122/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1122ParquetSingleColumn$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1122ParquetSingleColumn$' -count=1 -timeout=195s
