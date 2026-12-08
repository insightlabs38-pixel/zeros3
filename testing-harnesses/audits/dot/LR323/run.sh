#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
(cd lr323/source;go test -c -o ../bounded.test zeros3.go native_linux_test.go)>lr323/compile.log 2>&1
for f in curl-broad nginx-broad curl-changed jq-changed;do
 LR323_INPUT="$r/lr323/$f" GOMAXPROCS=1 lr323/bounded.test -test.v -test.run '^TestLR323TwoLevelLZRC$' -test.count=2 >"lr323/$f.log" 2>&1
done
