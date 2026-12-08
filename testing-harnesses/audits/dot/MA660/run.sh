#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma660/tmp
export TMPDIR="$r/ma660/tmp" MA657_CORPUS="$r/lr330/corpus" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma660/filesystem.txt
(cd ma660/source;go test -c -o ../screen.test)>ma660/compile.log 2>&1
(cd ma660/source;../screen.test -test.v -test.run '^TestMA660PinnedWriterForgetsAndCloses$' -test.count=3)>ma660/lifecycle.log 2>&1
for a in base receipt concurrent alias;do
 (cd ma660/source;MA660_MODE="$a" ../screen.test -test.v -test.run '^TestMA660RealSignedCapacity$' -test.count=2)>"ma660/$a.log" 2>&1
done
(cd ma660/source;go test -race -v -run '^TestMA660PinnedWriterForgetsAndCloses$' -count=2)>ma660/race.log 2>&1
