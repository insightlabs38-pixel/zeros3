#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma797/run.exit.tmp; mv -f ma797/run.exit.tmp ma797/run.exit' EXIT
test "$(cat ma790/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma797/tmp" MA797_NAMES="$PWD/ma724/raw/names.txt"
if ! grep -q '^var ma797ReuseFD bool$' ma797/source/zeros3.go 2>/dev/null; then
 cp -anl ma790/qual/. ma797/source/
 find ma797/source -maxdepth 1 -name 'ma*_test.go' -delete
 cp ma797/ma797_test.go.txt ma797/source/ma797_test.go
 python ma797/instrument.py
fi
gofmt -w ma797/source/{ma797_test.go,zeros3.go}
(cd ma797/source;go test -c -o ../screen.test)>ma797/raw/compile.log 2>&1
ma797/screen.test -test.v -test.run '^TestMA797' -test.timeout=185s >ma797/raw/matrix.log 2>&1
