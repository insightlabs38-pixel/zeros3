#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr407/run.exit ] && [ "$(cat lr407/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/lr407/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr407/tmp"
printf 'module lr407\ngo 1.27\n' >lr407/src/go.mod
cp lr407/receipt_test.go lr407/src/lr407_test.go
python3 lr407/generate.py
gofmt -w lr407/src/*.go
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum lr407/src/*)"
cd lr407/src
run_phase exact ../raw/exact.log go test -v -run '^TestLR407' -count=1 -timeout=120s
run_phase bench ../raw/matrix.log go test -run '^$' -bench '^BenchmarkLR407Cutter$' -benchtime=55ms -count=2 -timeout=180s
