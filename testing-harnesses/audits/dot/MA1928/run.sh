#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1928/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
test "$(git hash-object "$base/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
for x in 1907 1926;do test "$(cat ma$x/run.exit)" = 0;done
cp ma1907/src/zeros3.go ma1928/src/
python3 ma1928/generate.py ma1928/src/zeros3.go ma1926/src/zeros3.go
cp ma1928/ma1928_test.go ma1928/src/
gofmt -w ma1928/src/*.go
cd ma1928/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum *.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env GOTMPDIR="$PWD/../tmp" go test -short -v -count=1 -run '^TestMA1928DenseAndSparseFilesStayExact$' -timeout=150s zeros3.go ma1928_test.go
test "$(grep -c 'MA1928 row' ../raw/native.log)" = 16
printf '0\n' >../run.exit
