#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2427/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2427/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2427/src/; done
rm -f ma2427/src/zeros3.go
cp "$base/zeros3.go" ma2427/src/
cp ma2427/ma2427_test.go ma2427/src/
python3 ma2427/generate.py ma2427/src/zeros3.go ma2427/src/xml_header_test.go
gofmt -w ma2427/src/{ma2427_test,xml_header_test}.go
cd ma2427/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2427_test.go xml_header_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2427RawMultipartListXML|DF68ResponseTypesMatchEncodingXML|ListMultipartUploads_XMLSpecialCharactersAndLongKeys)$' -count=1 -timeout=125s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2427$' -benchtime=120ms -count=5 -timeout=130s
printf '0\n' >../run.exit
