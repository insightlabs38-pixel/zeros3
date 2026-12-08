#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma658/tmp
export TMPDIR="$r/ma658/tmp" MA657_CORPUS="$r/lr330/corpus" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
(cd lr330;sha256sum -c corpus.sha256)>ma658/corpus.log
df -T "$TMPDIR" >ma658/filesystem.txt
(cd ma658/source;go test -c -o ../screen.test)>ma658/compile.log 2>&1
for a in base physical alias;do mode=0;test "$a" != physical || mode=1
 (cd ma658/source; MA658_PHYSICAL=$mode ../screen.test -test.v -test.run '^TestMA658PhysicalReferenceSigned$' -test.count=2)>"ma658/$a.log" 2>&1
done
