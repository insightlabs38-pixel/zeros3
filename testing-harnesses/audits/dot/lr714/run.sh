#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f lr714/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/lr714/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" lr714/src/; done
rm -f lr714/src/zeros3.go
cp "$base/zeros3.go" lr714/src/
python3 lr714/generate.py lr714/src/zeros3.go
cp lr714/lr714_test.go lr714/src/
gofmt -w lr714/src/lr714_test.go
cd lr714/src
export LR631_CORPUS="$PWD/../../lr621/corpus" LR642_EXT4="$PWD/../tmp"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go lr714_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env ZEROS3_REMOTE_DISK_CACHE_MIB=0 TMPDIR="$PWD/../tmp" GOTMPDIR="$tmp" go test -short -v -run "^TestLR714VerifiedNarrowSpanCache$" -count=1 -timeout=420s
printf '0\n' >../run.exit
