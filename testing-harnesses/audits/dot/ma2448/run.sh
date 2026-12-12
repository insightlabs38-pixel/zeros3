#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2448/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2448/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2448/src/; done
rm -f ma2448/src/zeros3.go
cp "$base/zeros3.go" ma2448/src/
test "$(cat ma2447/run.exit)" = 0
test "$(git hash-object ma2444/src/zeros3.go)" = bc18fc292bcf399b5aa11ce3afb881f0cbb76a84
cp ma2444/src/{zeros3.go,stock_upload_test.go,ma2417_test.go} ma2448/src/
cp ma2447/ma2447_test.go ma2448/src/
cp ma2448/ma2448_test.go ma2448/src/
python3 ma2448/generate.py ma2448/src/zeros3.go
gofmt -w ma2448/src/{zeros3,ma2447_test,ma2448_test}.go
cd ma2448/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2417_test.go stock_upload_test.go ma2447_test.go ma2448_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2448RandomizedGroupedPressure$' -count=1 -timeout=145s
test "$(grep -c 'MA2448 row' ../raw/native.log)" = 20
grep -q '^--- PASS: TestMA2448RandomizedGroupedPressure' ../raw/native.log
printf '0\n' >../run.exit
