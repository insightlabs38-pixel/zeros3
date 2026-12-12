#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2395/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2395/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2395/src/; done
rm -f ma2395/src/zeros3.go
cp "$base/zeros3.go" ma2395/src/
test "$(cat ma2390/run.exit)" = 0
patch --batch --fuzz=0 -d ma2395/src -p1 <ma2390/df84-85-refresh-quiet-segment-price.patch
test "$(git hash-object ma2395/src/zeros3.go)" = ef90c343c685d70ed592c8f1d3a0a49d297c31c7
python3 ma2395/generate.py ma2395/src/zeros3.go
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
cp ma2395/ma2395_test.go ma2390/src/ma2390_test.go ma2395/src/
gofmt -w ma2395/src/{zeros3,ma2395_test}.go
cd ma2395/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2395_test.go ma2390_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA(2390QuietPriceRefresh|2395QuietPrice(UnrelatedMarks|TrueLiveness))$' -count=1 -timeout=320s
grep -q '^--- PASS: TestMA2395QuietPriceUnrelatedMarks' ../raw/native.log
grep -q '^--- PASS: TestMA2395QuietPriceTrueLiveness' ../raw/native.log
printf '0\n' >../run.exit
