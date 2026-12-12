#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2406/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2406/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2406/src/; done
rm -f ma2406/src/zeros3.go
cp "$base/zeros3.go" ma2406/src/
test "$(cat ma2394/run.exit)" = 0
test "$(cat ma2398/run.exit)" = 0
python3 ma2394/generate.py ma2406/src/zeros3.go
gofmt -w ma2406/src/zeros3.go
test "$(git hash-object ma2406/src/zeros3.go)" = e6faac2fd76cfd06024f51c99c9079028db7259b
test "$(cat ma2402/run.exit)" = 0
python3 ma2402/generate.py ma2406/src/zeros3.go
python3 ma2406/generate.py ma2406/src/zeros3.go
(cd lr621/corpus; sha256sum -c ../../ma2406/curl-release.sha256)
cp ma2406/ma2406_test.go ma2406/src/
gofmt -w ma2406/src/{zeros3,ma2406_test}.go
cd ma2406/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2406_test.go ../curl-release.sha256);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2406(VictimGuard|CurlWideHoldout)$' -count=1 -timeout=600s
grep -q '^--- PASS: TestMA2406CurlWideHoldout' ../raw/native.log
grep -q '^--- PASS: TestMA2406VictimGuard' ../raw/native.log
printf '0\n' >../run.exit
