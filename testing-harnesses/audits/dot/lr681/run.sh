#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f lr681/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/lr681/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" lr681/src/; done
rm -f lr681/src/zeros3.go
cp "$base/zeros3.go" lr681/src/
python3 lr681/generate.py lr681/src/zeros3.go
cp lr681/lr681_test.go lr681/src/
cp lr678/lr678_test.go lr679/lr679_test.go lr680/lr680_test.go lr681/src/
cp lr651/src/lr651_test.go lr651/src/lr651_match_test.go lr681/src/
gofmt -w lr681/src/lr681_test.go
cd lr681/src
export LR631_CORPUS="$PWD/../../lr621/corpus" LR642_EXT4="$PWD/../tmp"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go lr681_test.go lr678_test.go lr679_test.go lr680_test.go lr651_test.go lr651_match_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env TMPDIR="$PWD/../tmp" GOTMPDIR="$tmp" go test -short -v -run '^TestLR681ReframeReleaseHistory$' -count=1 -timeout=160s
printf '0\n' >../run.exit
