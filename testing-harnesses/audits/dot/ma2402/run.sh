#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2402/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2402/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2402/src/; done
rm -f ma2402/src/zeros3.go
cp "$base/zeros3.go" ma2402/src/
test "$(cat ma2394/run.exit)" = 0
test "$(cat ma2398/run.exit)" = 0
python3 ma2394/generate.py ma2402/src/zeros3.go
gofmt -w ma2402/src/zeros3.go
test "$(git hash-object ma2402/src/zeros3.go)" = e6faac2fd76cfd06024f51c99c9079028db7259b
python3 ma2402/generate.py ma2402/src/zeros3.go
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
python3 ma2402/generate-test.py ma2394/src/ma2394_test.go ma2402/src/ma2402_test.go
cp ma2402/admission_test.go ma2402/src/
gofmt -w ma2402/src/{zeros3,ma2402_test,admission_test}.go
cd ma2402/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2402_test.go admission_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2402(AdmissionGuards|WindowedAdaptiveSlots)$' -count=1 -timeout=480s
grep -q '^--- PASS: TestMA2402WindowedAdaptiveSlots' ../raw/native.log
printf '0\n' >../run.exit
