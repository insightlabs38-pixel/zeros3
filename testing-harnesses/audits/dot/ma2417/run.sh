#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2417/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2417/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2417/src/; done
rm -f ma2417/src/zeros3.go
cp "$base/zeros3.go" ma2417/src/
test "$(cat ma2414/run.exit)" = 0
python3 ma2410/generate.py ma2417/src/zeros3.go
python3 ma2411/generate.py ma2417/src/zeros3.go
python3 ma2417/generate.py ma2417/src/zeros3.go
python3 ma2417/generate-test.py "$base/zeros3.go" ma2408/ma2408_test.go ma2417/src/stock_upload_test.go
cp ma2417/ma2417_test.go ma2417/src/
gofmt -w ma2417/src/{zeros3,stock_upload_test,ma2417_test}.go
cd ma2417/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2417_test.go stock_upload_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2417SignedMultipartLoopback$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA2417SignedMultipartLoopback' ../raw/native.log
printf '0\n' >../run.exit
