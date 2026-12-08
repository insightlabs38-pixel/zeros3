#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
(cd lr331/source;go test -c -o ../trial.test zeros3.go lr331_linux_test.go)>lr331/compile.log 2>&1
for f in curl nginx jq;do LR331_INPUT="$r/lr331/$f" GOMAXPROCS=1 lr331/trial.test -test.v -test.run '^TestLR331RetentionClasses$' -test.count=2 >"lr331/$f.log" 2>&1;done
