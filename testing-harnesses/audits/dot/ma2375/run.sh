#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2375/run.exit ] || exit 0
if [ -f run-tools/reclaim-generated-space.py ]; then python3 run-tools/reclaim-generated-space.py; fi
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2375/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2375/src/; done
rm -f ma2375/src/zeros3.go
cp "$base/zeros3.go" ma2375/src/
python3 ma2375/generate.py ma2375/src/zeros3.go
cp ma2375/ma2375_test.go ma2375/src/
gofmt -w ma2375/src/ma2375_test.go
cd ma2375/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2375_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log go test -short -v -run "^TestMA2375PrefetchAcrossBundleMembers$" -count=1 -timeout=320s
printf '0\n' >../run.exit
