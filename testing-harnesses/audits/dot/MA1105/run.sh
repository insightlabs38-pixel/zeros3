#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1105/run.exit ] && [ "$(cat ma1105/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1105/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1103/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1105/tmp"
cp ma879/pristine/*_test.go ma1105/src/
cp df6566/pristine/{go.mod,*_test.go} ma1105/src/
cp ma1105/receipt_test.go ma1105/src/ma1105_test.go
python3 ma1105/generate.py
gofmt -w ma1105/src/{zeros3,ma1105_test}.go
sha256sum ma863/data/{wide_plain,wide_snappy}.parquet >ma1105/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1105/src/*.go ma1105/raw/input-pins.txt)"
cd ma1105/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1105MixedKinds$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1105MixedKinds$' -count=1 -timeout=195s
