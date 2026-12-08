#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma670/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma670/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma670/filesystem.txt
(cd ma670/source;go test -c -o ../screen.test)>ma670/compile.log 2>&1
(cd ma670/source;../screen.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1)>ma670/guard.log 2>&1 && echo PASS >ma670/guard.status || echo HOLD >ma670/guard.status
status=0
for label in base pooled alias;do
 (cd ma670/source;MA670_MODE=$label ../screen.test -test.v -test.run '^TestMA670WriteNativePlanPayloads$' -test.count=2)>"ma670/$label.log" 2>&1 || status=1
done
exit "$status"
