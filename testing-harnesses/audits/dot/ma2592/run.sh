#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2592/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(cat ma2589/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2592/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2592/src/;done
cp "$base/zeros3.go" ma2592/src/
python3 ma2592/build_test.py ma2589/src/ma2589_test.go ma2592/src/ma2592_test.go
cp ma2584/ma2584_test.go ma2592/src/ma2584_fixture_test.go
gofmt -w ma2592/src/ma2592_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2592/src/{zeros3.go,ma2592_test.go,ma2584_fixture_test.go});$GOMAXPROCS"
cd ma2592/src
run_phase native ../raw/native.log go test -short -v -run '^TestMA2592AuthoritySharedDiscovery$' -count=1 -timeout=225s
test "$(grep -c 'MA2592 rep=' ../raw/native.log)" = 9
printf '0\n' >../run.exit
