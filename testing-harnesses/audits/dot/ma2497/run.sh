#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2497/run.exit ] || exit 0
test "$(cat ma2473/run.exit)" = 0
test "$(cat ma2489/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2497/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2497/src/; done
rm -f ma2497/src/zeros3.go
cp "$base/zeros3.go" ma2497/src/
python3 ma2473/generate.py ma2497/src/zeros3.go
gofmt -w ma2497/src/zeros3.go
test "$(git hash-object ma2497/src/zeros3.go)" = "$(head -1 ma2473/raw/candidate.hashes)"
cp ma2497/ma2497_test.go ma2497/src/
python3 ma2497/generate.py ma2497/src/zeros3.go
gofmt -w ma2497/src/zeros3.go
cd ma2497/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_test.go ma2497_test.go);$GOMAXPROCS"
run_phase focus ../raw/native.log go test -short -v -run '^TestMA2497SignedMetadataHeavyReplication$' -count=1 -timeout=215s
test "$(grep -c 'MA2497 row' ../raw/native.log)" = 30
printf '0\n' >../run.exit
