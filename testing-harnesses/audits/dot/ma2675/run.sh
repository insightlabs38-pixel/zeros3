#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2400 9
test ! -f ma2675/run.exit || exit 0
original="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$original")" = fdb3c553890488ad1c9da2f38c94a96513e60944
python3 ma2670/extract.py "$original" ma2675/src/page.go
sed 's/^func main()/func previousPagePanel()/' ma2670/main.go >ma2675/src/archive.go
export TMPDIR="$r/ma2675/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1"
gofmt -w ma2675/packed_pages.go
cp ma2675/packed_pages.go ma2675/src/
go run ma2675/src/{page.go,archive.go,packed_pages.go} lr735/fixture/cmake-4.3.6.tar.gz lr735/fixture/curl-8.24.0.tar.gz >ma2675/raw/results.jsonl
test "$(wc -l <ma2675/raw/results.jsonl)" = 24
printf '0\n' >ma2675/run.exit
