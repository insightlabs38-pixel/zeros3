#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma699/tmp
avail=$(df -B1 --output=avail "$r"|tail -1);test "$avail" -ge $((2300*1024*1024))||exit 4
export TMPDIR="$r/ma699/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma699/filesystem.txt
(cd ma699/source;go test -c -o ../screen.test)>ma699/compile.log 2>&1
(cd ma699/source;../screen.test -test.v -test.run '^(TestMA699BallastProcessCuts|TestDF55SpaceBallastLifecycle)$' -test.timeout=30s -test.count=1)>ma699/matrix.log 2>&1
