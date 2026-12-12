#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2412/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2412/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2412/src/; done
rm -f ma2412/src/zeros3.go
cp "$base/zeros3.go" ma2412/src/
test "$(cat ma2408/run.exit)" = 0
python3 ma2411/generate.py ma2412/src/zeros3.go
python3 ma2412/generate.py ma2412/src/zeros3.go
python3 ma2412/generate-test.py ma2408/ma2408_test.go ma2412/src/ma2412_test.go
gofmt -w ma2412/src/{zeros3,ma2412_test}.go
cd ma2412/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2412_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2412(UploadFrontPageExact|SignedUploadFrontPage)$' -count=1 -timeout=320s
grep -q '^--- PASS: TestMA2412UploadFrontPageExact' ../raw/native.log
grep -q '^--- PASS: TestMA2412SignedUploadFrontPage' ../raw/native.log
run_phase bytes ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2412UploadFrontPage$' -benchmem -benchtime=80ms -count=5 -timeout=180s
printf '0\n' >../run.exit
