#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1089/run.exit ] && [ "$(cat ma1089/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1089/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1080/run.exit)" = 0
test -s ma1089/raw/input-pins.txt
sha256sum -c ma1089/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1089/tmp"
cp ma879/pristine/*_test.go ma1089/src/
cp df6566/pristine/{go.mod,*_test.go} ma1089/src/
cp ma1080/src/zeros3.go ma1089/src/zeros3.go
cp ma1089/receipt_test.go ma1089/src/ma1089_test.go
gofmt -w ma1089/src/ma1089_test.go
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1089/src/*.go ma1089/raw/input-pins.txt)"
cd ma1089/src
run_phase native ../raw/native.log go test -short -v -run '^TestMA1089ArchiveAndReplay$' -count=1 -timeout=200s
