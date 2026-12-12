#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2316/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2316/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2316/src/; done
rm -f ma2316/src/zeros3.go
cp "$base/zeros3.go" ma2316/src/
for stage in ma2303 ma2307 ma2311;do
 test "$(cat "$stage/run.exit")" = 0
 python3 "$stage/generate.py" ma2316/src/zeros3.go
done
sed -i 's/len(b.entries)>=256/len(b.entries)>=1024/' ma2316/src/zeros3.go
cp ma2316/ma2316_test.go ma2316/src/
gofmt -w ma2316/src/ma2316_test.go
cd ma2316/src
export LR631_CORPUS="$PWD/../../lr621/corpus" LR642_EXT4="$PWD/../tmp"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2316_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env TMPDIR="$PWD/../tmp" GOTMPDIR="$tmp" go test -short -v -run "^TestMA2316WholeRepackFinalizationAblation$" -count=1 -timeout=240s
printf '0\n' >../run.exit
