#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1913/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
test "$(git hash-object "$base/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
cp "$base/zeros3.go" ma1913/src/
mkdir -p "$tmp/historical"
cp "$base/zeros3.go" "$tmp/historical/zeros3.go"
patch --batch --fuzz=0 -p1 -d "$tmp/historical" <ma1913/df39-ma47-contiguous.patch >ma1913/raw/historical-apply.log
python3 ma1913/generate.py ma1913/src/zeros3.go "$tmp/historical/zeros3.go"
cp ma1913/ma1913_test.go ma1913/src/
python3 run-tools/extract-signed-fixture.py "$base" ma1913/src/audit_fixture_test.go
gofmt -w ma1913/src/*.go
cd ma1913/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum *.go ../tmp/ssa.tar);$GOMAXPROCS"
run_phase probe ../raw/native.log env GOTMPDIR="$PWD/../tmp" MA1913_CORPUS="$PWD/../tmp/ssa.tar" go test -short -v -count=1 -run '^TestMA1913VerifiedWidePackStageHoldout$' -timeout=150s zeros3.go ma1913_test.go audit_fixture_test.go
test "$(grep -c 'MA1913 row' ../raw/native.log)" = 12
printf '0\n' >../run.exit
