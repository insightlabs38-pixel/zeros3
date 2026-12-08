#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p lr335/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || { echo "Not enough safe scratch for native compilation" >&2;exit 4; }
export TMPDIR="$r/lr335/tmp" MA657_CORPUS="$r/lr330/corpus" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >lr335/filesystem.txt
(cd lr335/source;go test -c -o ../screen.test)>lr335/compile.log 2>&1
for label in base punch alias; do
 (cd lr335/source;LR335_MODE=$label ../screen.test -test.v -test.run '^TestLR335ReclaimSigned$' -test.count=2)>"lr335/$label.log" 2>&1
done
