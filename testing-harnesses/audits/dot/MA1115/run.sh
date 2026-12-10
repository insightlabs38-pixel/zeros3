#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1115/run.exit ] && [ "$(cat ma1115/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1115/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1107/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1115/tmp"
cp ma879/pristine/*_test.go ma1115/src/
cp df6566/pristine/{go.mod,*_test.go} ma1115/src/
cp ma1115/receipt_test.go ma1115/src/ma1115_test.go
cp ma1115/{charge_test,projected_test}.go ma1115/src/
python3 ma1115/generate.py
gofmt -w ma1115/src/{zeros3,ma1115_test,charge_test,projected_test}.go
sha256sum ma863/data/{wide_plain,wide_snappy,pa_rg500}.parquet ma1089/fixtures/wide-v2-snappy.parquet >ma1115/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1115/src/*.go ma1115/raw/input-pins.txt)"
cd ma1115/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1115(SignedSharedCache|ColdProjected)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1115(SignedSharedCache|ColdProjected)$' -count=1 -timeout=195s
