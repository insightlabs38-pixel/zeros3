#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma657/tmp
export TMPDIR="$r/ma657/tmp" MA657_CORPUS="$r/lr330/corpus" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
(cd lr330;sha256sum -c corpus.sha256)>ma657/corpus.log
df -T "$TMPDIR" >ma657/filesystem.txt
(cd ma657/source;go test -c -o ../native.test)>ma657/compile.log 2>&1
for a in default demand;do t=0;test "$a" != demand || t=1
(cd ma657/source;MA657_DEMAND=$t ../native.test -test.v -test.run '^TestMA657ExactSignedCachePricing$' -test.count=2)> "ma657/$a.log" 2>&1
done
