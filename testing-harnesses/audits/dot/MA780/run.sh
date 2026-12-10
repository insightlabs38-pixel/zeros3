#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma780/run.exit.tmp; mv -f ma780/run.exit.tmp ma780/run.exit' EXIT
test "$(cat ma778/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma780/tmp" MA780_NAMES="$PWD/ma724/raw/names.txt"
# If the computer disconnected after staging, keep the exact prepared source.
if ! grep -q '^var ma780Observed bool$' ma780/source/zeros3.go 2>/dev/null; then
  cp -anl ma778/source/. ma780/source/
  find ma780/source -maxdepth 1 -name 'ma*_test.go' -delete
  cp ma780/ma780_test.go.txt ma780/source/ma780_test.go
  python ma780/instrument.py
fi
gofmt -w ma780/source/{zeros3.go,ma780_test.go}
(cd ma780/source;go test -c -o ../screen.test)>ma780/raw/compile.log 2>&1
ma780/screen.test -test.v -test.run '^TestMA780' -test.timeout=210s >ma780/raw/matrix.log 2>&1
