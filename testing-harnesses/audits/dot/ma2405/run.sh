#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2405/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2405/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2405/src/; done
rm -f ma2405/src/zeros3.go
cp "$base/zeros3.go" ma2405/src/
test "$(cat ma2404/run.exit)" = 0
python3 ma2401/generate.py ma2405/src/zeros3.go
python3 ma2404/generate.py ma2405/src/zeros3.go
python3 ma2405/generate.py ma2405/src/zeros3.go
python3 ma2405/generate-test.py ma2404/ma2404_test.go ma2405/src/ma2405_test.go
gofmt -w ma2405/src/{zeros3,ma2405_test}.go
cd ma2405/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2405_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2405OptimizeRecordMatches$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA2405OptimizeRecordMatches' ../raw/native.log
printf '0\n' >../run.exit
