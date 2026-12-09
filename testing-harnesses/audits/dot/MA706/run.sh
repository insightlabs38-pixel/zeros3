#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$r/ma706/tmp"
cp -l df60/go.mod df60/*_test.go ma706/source/
cp ma706/ma706_test.go ma706/source/
python3 ma706/instrument.py df60/zeros3.go ma706/source/zeros3.go
(cd ma706/source;go test -v -run '^TestMA706ConcurrentFailedDeletes$' -count=2 -timeout=30s)>ma706/raw/matrix.log 2>&1
