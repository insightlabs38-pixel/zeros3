#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2685/run.exit || exit 0
test "$(cat ma2683/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2683/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2683/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2685/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2685/src/;done
cp "$source" ma2685/src/zeros3.go
gofmt -w ma2685/wide_manifest_test.go
cp ma2685/wide_manifest_test.go ma2685/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2685/src/{zeros3.go,wide_manifest_test.go,manifest_pass_test.go,stock_manifest_test.go});$GOMAXPROCS"
cd ma2685/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2685WideManifestProjectionKeepsExactOrder$' -count=2 -timeout=110s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2685WideManifests$' -benchmem -benchtime=100ms -count=5 -timeout=175s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA2685WideManifestProjectionKeepsExactOrder$' -count=1 -timeout=110s
printf '0\n' >../run.exit
