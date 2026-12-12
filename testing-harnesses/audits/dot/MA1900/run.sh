#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1900/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
test "$(git hash-object "$base/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
cp "$base/zeros3.go" ma1900/src/
python3 ma1900/generate.py ma1900/src/zeros3.go
mkdir -p "$tmp/historical"
cp "$base/zeros3.go" "$tmp/historical/zeros3.go"
patch --batch --fuzz=0 -p1 -d "$tmp/historical" <ma1900/df39-ma55-tomb.patch >ma1900/raw/historical-apply.log
python3 ma1900/add-stream.py ma1900/src/zeros3.go "$tmp/historical/zeros3.go"

cp ma1900/ma1900_test.go ma1900/src/
gofmt -w ma1900/src/*.go
cd ma1900/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum *.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env GOTMPDIR="$PWD/../tmp" go test -short -v -count=1 -run '^TestMA1900SimilarityTombstoneAlloc$' -timeout=150s zeros3.go ma1900_test.go
test "$(grep -c 'MA1900 row' ../raw/native.log)" = 64
printf '0\n' >../run.exit
