#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2705 9
test ! -f ma2718/run.exit || exit 0
test "$(cat ma2717/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2717/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2717/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2718/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2718/src/;done
test "$(cat ma2705/run.exit)" = 0
export MA2718_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz"
export MA2718_BEFORE="$r/ma2705/tmp/build-amd64" MA2718_AFTER="$r/ma2717/tmp/build-amd64"
export MA2718_CURL_A="$r/lr735/fixture/curl-8.23.0.tar.gz" MA2718_CURL_B="$r/lr735/fixture/curl-8.24.0.tar.gz"
cp "$source" ma2718/src/zeros3.go
gofmt -w ma2718/paired_verify_cli_test.go
cp ma2718/paired_verify_cli_test.go ma2718/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2718/src/{zeros3.go,paired_verify_cli_test.go} "$MA2718_BEFORE" "$MA2718_AFTER" "$MA2718_CMAKE" "$MA2718_CURL_A" "$MA2718_CURL_B");$GOMAXPROCS"
cd ma2718/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2718PairedVerifyCLI$' -count=1 -timeout=275s
printf '0\n' >../run.exit
