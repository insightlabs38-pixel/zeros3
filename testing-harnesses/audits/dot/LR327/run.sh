#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd lr327/source;go test -c -o ../trace.test zeros3.go lr327_linux_test.go)>lr327/compile.log 2>&1
for a in curl-changed-deep curl-broad-deep nginx-broad-deep;do
 LR327_INPUT="$r/lr325/$a" GOMAXPROCS=1 lr327/trace.test -test.v -test.run '^TestLR327NativeDictDemand$' -test.count=2 >"lr327/$a.log" 2>&1
done
