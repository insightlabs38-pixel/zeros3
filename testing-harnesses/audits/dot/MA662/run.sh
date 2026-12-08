#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma662/tmp
export TMPDIR="$r/ma662/tmp" MA657_CORPUS="$r/lr330/corpus" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma662/filesystem.txt
(cd ma662/source;go test -c -o ../screen.test)>ma662/compile.log 2>&1
for a in base enough alias;do
 (cd ma662/source; MA662_MODE="$a" ../screen.test -test.v -test.run '^TestMA662HeadroomSigned$' -test.count=2)>"ma662/$a.log" 2>&1
done
