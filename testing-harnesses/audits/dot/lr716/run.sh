#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f lr716/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/lr716/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" lr716/src/; done
rm -f lr716/src/zeros3.go
cp "$base/zeros3.go" lr716/src/
python3 lr716/generate.py lr716/src/zeros3.go
cp lr716/lr716_test.go lr716/src/
gofmt -w lr716/src/lr716_test.go
cd lr716/src
export LR631_CORPUS="$PWD/../../lr621/corpus" LR642_EXT4="$PWD/../tmp"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go lr716_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env ZEROS3_REMOTE_DISK_CACHE_MIB=0 TMPDIR="$PWD/../tmp" GOTMPDIR="$tmp" go test -short -v -run "^TestLR716EqualBudgetPerStoreSpans$" -count=1 -timeout=420s
printf '0\n' >../run.exit
