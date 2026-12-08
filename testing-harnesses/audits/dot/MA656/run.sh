#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma656/tmp; export TMPDIR="$r/ma656/tmp"
test "$(df -Pk "$TMPDIR"|awk 'END{print $4}')" -gt 2097152
df -T "$TMPDIR" >ma656/filesystem.txt
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd ma656/source;go test -c -o ../measure.test)>ma656/compile.log 2>&1
(cd ma656/source;../measure.test -test.v -test.run '^TestMA656' -test.count=2)>ma656/native.log 2>&1
