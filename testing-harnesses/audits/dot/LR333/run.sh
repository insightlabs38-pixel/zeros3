#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p lr333/tmp
export TMPDIR="$r/lr333/tmp" MA657_CORPUS="$r/lr330/corpus" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >lr333/filesystem.txt
(cd lr333/source;go test -c -o ../screen.test)>lr333/compile.log 2>&1
for ar in 0:base 4:group4 16:group16 0:alias; do
 g=${ar%:*};label=${ar#*:}
 (cd lr333/source;LR333_GROUP=$g ../screen.test -test.v -test.run '^TestLR333GroupSigned$' -test.count=2)>"lr333/$label.log" 2>&1
done
