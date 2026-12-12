#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
base=recovery-df87-16a1be9/zeros3.go
src=lr735/tmp
test "$(git hash-object "$base")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
(cd lr735; sha256sum -c raw/references.sha256)
export GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2
python3 lr736/generate.py "$base" lr736/tmp/planner.go
cp lr736/trace.go lr736/tmp/trace.go
go build -p=1 -o lr736/tmp/trace lr736/tmp/{trace.go,planner.go}
for m in gzip plain; do
 lr736/tmp/trace "$src/curl-8.23.0-$m.refs" "$src/curl-8.24.0-$m.refs" >"lr736/raw/curl-$m.json"
 lr736/tmp/trace "$src/cmake-4.3.5-$m.refs" "$src/cmake-4.3.6-$m.refs" >"lr736/raw/cmake-$m.json"
done
python3 lr736/measure.py lr736/raw/{curl,cmake}-{plain,gzip}.json >lr736/raw/holdouts.csv
sha256sum lr736/raw/*.{json,csv} >lr736/raw/results.sha256
printf '0\n' >lr736/run.exit
