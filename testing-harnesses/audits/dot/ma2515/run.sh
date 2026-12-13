#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2515/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2515/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2515_CORPUS="$PWD/lr735/fixture"
export TMPDIR="$PWD/ma2515/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2515/generate.py ma2508/tmp/base/zeros3.go ma2515/src/zeros3.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2515/src/;done
git hash-object ma2515/src/zeros3.go >ma2515/raw/engine.blob
cp ma2515/ma2515_test.go ma2515/src/
gofmt -w ma2515/src/ma2515_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2515/src/{zeros3.go,ma2515_test.go});$GOMAXPROCS"
(cd ma2515/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2515SameSetContracts|TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack)$' -count=1 -timeout=150s)
(cd ma2515/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2515SameSetContracts|TestDF86ReplicationWindowFailureFallsBack)$' -count=1 -timeout=150s)
printf '0\n'  >ma2515/run.exit
