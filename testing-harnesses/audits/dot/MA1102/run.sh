#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1102/run.exit ] && [ "$(cat ma1102/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1102/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1099/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1102/tmp"
cp ma879/pristine/*_test.go ma1102/src/
cp df6566/pristine/{go.mod,*_test.go} ma1102/src/
cp ma1102/receipt_test.go ma1102/src/ma1102_test.go
cp ma1102/{charge_test,compact_test,support_test}.go ma1102/src/
sed 's/ma1099/ma1102/g' ma1099/src/zeros3.go >ma1102/src/zeros3.go
gofmt -w ma1102/src/{zeros3,ma1102_test,charge_test,compact_test,support_test}.go
sha256sum -c ma1102/raw/cold-pins.txt
cp ma1102/raw/cold-pins.txt ma1102/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1102/src/*.go ma1102/raw/input-pins.txt)"
cd ma1102/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1102ServingAdmission$' -count=1 -timeout=190s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1102ServingAdmission$' -count=1 -timeout=205s
