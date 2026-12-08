#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma676/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma676/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma676/filesystem.txt
(cd ma676/source;go test -c -o ../screen.test)>ma676/compile.log 2>&1
status=0
for label in base pooled alias;do
 (cd ma676/source;MA676_MODE=$label ../screen.test -test.v -test.run '^(TestMA676WarmNativePlans|TestMA676PooledInflateResetsAfterFailure)$' -test.count=2)>"ma676/$label.log" 2>&1||status=1
done
(cd ma676/source;../screen.test -test.v -test.run '^TestDF45ProducerIdentity$')>ma676/guard.log 2>&1 && echo PASS >ma676/guard.status || echo HOLD >ma676/guard.status
exit "$status"
