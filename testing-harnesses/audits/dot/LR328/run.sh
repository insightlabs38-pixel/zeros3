#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
(cd lr328/source;go test -c -o ../trace.test zeros3.go lr328_linux_test.go)>lr328/compile.log 2>&1
LR327_INPUT="$r/lr325/curl-changed-deep" GOMAXPROCS=1 lr328/trace.test -test.v -test.run '^TestLR328PageTape$' -test.count=2 >lr328/exact-tape.log 2>&1
python3 lr328/coalesce.py lr328/exact-tape.log >lr328/summary.tsv
