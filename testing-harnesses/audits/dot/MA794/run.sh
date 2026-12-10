#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma794/run.exit.tmp; mv -f ma794/run.exit.tmp ma794/run.exit' EXIT
test "$(cat ma790/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma794/tmp" MA794_NAMES="$PWD/ma724/raw/names.txt"
if ! grep -q '^var ma794Pool bool$' ma794/source/zeros3.go 2>/dev/null; then
 cp -anl ma790/qual/. ma794/source/
 find ma794/source -maxdepth 1 -name 'ma*_test.go' -delete
 cp ma794/ma794_test.go.txt ma794/source/ma794_test.go
 python ma794/instrument.py
fi
gofmt -w ma794/source/{ma794_test.go,zeros3.go}
(cd ma794/source;go test -c -o ../screen.test)>ma794/raw/compile.log 2>&1
ma794/screen.test -test.v -test.run '^TestMA794' -test.timeout=170s >ma794/raw/matrix.log 2>&1
