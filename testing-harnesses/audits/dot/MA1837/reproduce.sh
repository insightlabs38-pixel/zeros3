#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1837/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
test "$(git hash-object "$base/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
cp "$base/zeros3.go" ma1837/src/
python3 ma1836/generate.py ma1837/src/zeros3.go
python3 ma1837/generate.py ma1837/src/zeros3.go
cp ma1837/ma1837_test.go ma1837/src/
python3 run-tools/extract-signed-fixture.py "$base" ma1837/src/audit_fixture_test.go
gofmt -w ma1837/src/{zeros3.go,ma1837_test.go,audit_fixture_test.go}
cd ma1837/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1837_test.go audit_fixture_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env LR596_CORPUS="$PWD/../../ma1775/tmp/ssa.tar" go test -short -v -count=1 -run '^TestMA1837CoverageBitmap$' -timeout=150s zeros3.go ma1837_test.go audit_fixture_test.go
test "$(grep -c 'MA1837 row' ../raw/native.log)" = 48
printf '0\n' >../run.exit
