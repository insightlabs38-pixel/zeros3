#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")";mkdir -p ma659/tmp
export TMPDIR="$r/ma659/tmp" MA657_CORPUS="$r/lr330/corpus" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
(cd lr330;sha256sum -c corpus.sha256)>ma659/corpus.log
df -T "$TMPDIR" >ma659/filesystem.txt
(cd ma659/source;go test -c -o ../screen.test)>ma659/compile.log 2>&1
for a in base receipt alias;do m=0;test "$a" != receipt || m=1
 (cd ma659/source; MA658_PHYSICAL=$m ../screen.test -test.v -test.run '^TestMA659ConcurrentPhysicalCapacity$' -test.count=2)>"ma659/$a.log" 2>&1
done
