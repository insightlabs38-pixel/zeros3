#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p lr343/tmp
export TMPDIR="$r/lr343/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
test "$(cat ma678/run.exit)" = 0
df -T "$TMPDIR" >lr343/filesystem.txt
go build -o lr343/readbench lr343/readbench_linux.go
for f in typebox vuecore babel svelte;do lr343/readbench "ma678/entries/$f" 4096 >"lr343/$f.log" 2>&1;done
