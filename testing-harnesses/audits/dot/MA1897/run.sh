#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1897/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
test "$(git hash-object "$base/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
cp "$base/zeros3.go" ma1897/src/
python3 ma1897/generate.py ma1897/src/zeros3.go
cp ma1897/ma1897_test.go ma1897/src/
python3 run-tools/extract-signed-fixture.py "$base" ma1897/src/audit_fixture_test.go
python3 run-tools/extract-authority-fixture.py "$base" ma1897/src/authority_fixture_test.go
gofmt -w ma1897/src/*.go
cd ma1897/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum *.go ../tmp/net-http.tar);$GOMAXPROCS"
run_phase probe ../raw/native.log env GOTMPDIR="$PWD/../tmp" MA1897_CORPUS="$PWD/../tmp/net-http.tar" go test -short -v -count=1 -run '^TestMA1897BenignRepresentationPublicationBoundary$' -timeout=150s zeros3.go ma1897_test.go audit_fixture_test.go authority_fixture_test.go
test "$(grep -c 'MA1897 row' ../raw/native.log)" = 6
printf '0\n' >../run.exit
