#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd lr321/source;go test -c -o ../lr321.test zeros3.go storage_linux_test.go)>lr321/compile.log 2>&1
for f in curl nginx jq;do LR321_INPUT="$r/lr321/$f" GOMAXPROCS=1 lr321/lr321.test -test.v -test.run '^TestLR321BoundedNativeComponents$' -test.count=2 >"lr321/$f.log" 2>&1;done
