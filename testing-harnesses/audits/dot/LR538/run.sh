#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 600 9
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/lr538/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" lr538/src/; done
cp "$base/zeros3.go" lr538/src/
cp lr538/lr538_test.go lr538/src/
python3 lr538/generate.py lr538/src/zeros3.go
gofmt -w lr538/src/{zeros3.go,lr538_test.go}
cd lr538/src
set +e
go test -short -v -run '^TestLR538StockReclaim$' -count=1 -timeout=180s >../raw/native.log 2>&1
r=$?
set -e
printf '%s\n' "$r" >../run.exit
exit "$r"
