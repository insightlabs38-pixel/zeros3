#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2583/run.exit ]||exit 0
test "$(cat ma2582/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
for v in ma2581 ma2582;do
 test "$(git hash-object "$v/src/zeros3.go")" = "$(cat "$v/raw/engine.blob")"
done
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2583/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2583/src/;done
python3 ma2583/generate.py ma2581/src/zeros3.go ma2582/src/zeros3.go ma2583/src/zeros3.go ma2583/src/ma2583_dispatch_test.go
cp ma2583/ma2583_test.go ma2583/src/
gofmt -w ma2583/src/{zeros3.go,ma2583_dispatch_test.go,ma2583_test.go}
export MA2583_FIXTURE="$PWD/lr735/fixture/cmake-4.3.6.tar.gz"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2583/src/{zeros3.go,ma2583_dispatch_test.go,ma2583_test.go} "$MA2583_FIXTURE");$GOMAXPROCS"
cd ma2583/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2583ActualSignedRosterWindow$' -count=1 -timeout=260s
test "$(grep -c 'MA2583 files=' ../raw/focus.log)" = 27
printf '0\n' >../run.exit
