#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2506/run.exit ] || exit 0
test "$(cat ma2504/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2506/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2506/src/; done
rm -f ma2506/src/zeros3.go
cp "$base/zeros3.go" ma2506/src/
cp ma2506/ma2506_test.go ma2506/src/
python3 ma2506/generate.py ma2506/src/zeros3.go
gofmt -w ma2506/src/{zeros3,ma2506_test}.go
cd ma2506/src
export LR735_FIXTURE="$PWD/../../lr735/fixture"
(cd "$LR735_FIXTURE"; sha256sum -c ../raw/archives.sha256)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_test.go ma2506_test.go "$LR735_FIXTURE"/../raw/archives.sha256);$GOMAXPROCS"
run_phase focus ../raw/native.log go test -short -v -run '^TestMA2506V1SignedLocalRanges$' -count=1 -timeout=220s
test "$(grep -c 'MA2506 row' ../raw/native.log)" = 12
printf '0\n' >../run.exit
