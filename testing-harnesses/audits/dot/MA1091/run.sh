#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1091/run.exit ] && [ "$(cat ma1091/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1091/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1087/run.exit)" = 0
sha256sum -c ma1087/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1091/tmp"
cp df6566/pristine/go.mod ma1091/src/
cp ma1087/src/zeros3.go ma1091/src/zeros3.go
cp ma1091/receipt_test.go ma1091/src/ma1091_test.go
gofmt -w ma1091/src/ma1091_test.go
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1091/src/*.go ma1087/raw/input-pins.txt)"
cd ma1091/src
run_phase native ../raw/native.log go test -short -v -run '^TestMA1091WarmedTrace$' -count=1 -timeout=140s
