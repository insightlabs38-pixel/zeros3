#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2371/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2371/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(cat ma2367/run.exit)" = 0
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2371/src/; done
rm -f ma2371/src/zeros3.go
cp "$base/zeros3.go" ma2371/src/
patch --batch --fuzz=0 -d ma2371/src -p1 <ma2367/df82-83-refresh-local-metadata-hints.patch
test "$(git hash-object ma2371/src/zeros3.go)" = e34bc484ece486c65239d2c3bf1eeb387acd15ac
python3 ma2371/generate-test.py ma2361/ma2361_test.go ma2371/src/ma2371_test.go
gofmt -w ma2371/src/ma2371_test.go
cd ma2371/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2371_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2371FullPlacementRetention$' -count=1 -timeout=120s
grep -q '^--- PASS: TestMA2371FullPlacementRetention' ../raw/native.log
printf '0\n' >../run.exit
