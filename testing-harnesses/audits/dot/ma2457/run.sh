#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2457/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2457/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
if [ ! -s "$base/zeros3_df87_test.go" ]; then
 python3 run-tools/restore-pinned-root.py ma2452/root-manifest.json "$base"
fi
test "$(git hash-object "$base/zeros3.go")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
test "$(git hash-object "$base/zeros3_df87_test.go")" = 0fef08f529373fc581c89e74a506a94ccadacca6
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2457/src/; done
rm -f ma2457/src/zeros3.go
cp "$base/zeros3.go" ma2457/src/
test "$(cat ma2455/run.exit)" = 0
cp ma2455/src/zeros3.go ma2457/src/
cp ma2457/ma2457_test.go ma2457/src/
gofmt -w ma2457/src/ma2457_test.go
cd ma2457/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2457_test.go);$GOMAXPROCS"
run_phase full ../raw/native.log go test -short -v -run '^TestMA2457LargerDeepVerifySelection$' -count=1 -timeout=240s
test "$(grep -c 'MA2457 row' ../raw/native.log)" = 18
grep -q '^--- PASS: TestMA2457LargerDeepVerifySelection' ../raw/native.log
printf '0\n' >../run.exit
