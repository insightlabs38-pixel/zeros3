#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2429/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2429/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2429/src/; done
rm -f ma2429/src/zeros3.go
cp "$base/zeros3.go" ma2429/src/
test "$(cat ma2417/run.exit)" = 0
test "$(git hash-object ma2417/src/zeros3.go)" = 58bdabefd80e0336495ce7fe35ec6cb4569e6189
cp ma2417/src/{zeros3.go,stock_upload_test.go,ma2417_test.go} ma2429/src/
cp ma2429/ma2429_test.go ma2429/src/
gofmt -w ma2429/src/ma2429_test.go
cd ma2429/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2417_test.go stock_upload_test.go ma2429_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2429ExactMultipartRosterRevision$' -count=1 -timeout=80s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2429$' -benchtime=100ms -count=3 -timeout=180s
printf '0\n' >../run.exit
