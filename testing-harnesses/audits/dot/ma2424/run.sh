#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2424/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2424/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2424/src/; done
rm -f ma2424/src/zeros3.go
cp "$base/zeros3.go" ma2424/src/
test "$(cat ma2421/run.exit)" = 0
test "$(git hash-object ma2421/src/zeros3.go)" = 9c2a5bddf8f64eeb216b239db0e02c1f3c942fce
cp ma2421/src/{zeros3.go,ma2421_test.go} ma2424/src/
cp ma2424/ma2424_test.go ma2424/src/
gofmt -w ma2424/src/ma2424_test.go
cd ma2424/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2421_test.go ma2424_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2424MultipartStatsWriterWait$' -count=1 -timeout=120s
test "$(grep -c 'MA2424 row' ../raw/native.log)" = 16
grep -q '^--- PASS: TestMA2424MultipartStatsWriterWait' ../raw/native.log
printf '0\n' >../run.exit
