#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2644/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2644/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2644/src/;done
test "$(cat ma2634/run.exit)" = 0
test "$(cat ma2635/run.exit)" = 0
test "$(git hash-object ma2634/src/zeros3.go)" = 26bce9d2704bb54641600ac005ad3a6011fc9ba8
python3 ma2635/patch.py ma2634/src/zeros3.go ma2644/tmp/recovery.go
python3 ma2644/patch.py ma2644/tmp/recovery.go ma2644/src/zeros3.go
cp ma2601/original/zeros3_df88_test.go ma2644/ma2644_test.go ma2600/ma2600_test.go ma2637/ma2637_test.go ma2644/src/
gofmt -w ma2644/src/{zeros3,ma2644_test}.go
git hash-object ma2644/src/zeros3.go >ma2644/raw/engine.blob
export MA2644_ARCHIVE="$PWD/lr735/fixture/cmake-4.3.6.tar.gz"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2644/src/{zeros3,zeros3_df88_test,ma2644_test,ma2600_test,ma2637_test}.go "$MA2644_ARCHIVE");$GOMAXPROCS"
cd ma2644/src
tests='^(TestMA2644InitialProjectionNeverEntersReplyRecovery|TestMA2600NativeDestinationProjection|TestMA2637NativeReplicaPreservesNewerGeneration|TestDF86ReplicationWindowsOverlap)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=205s
test "$(grep -c 'MA2644 mode=' ../raw/focus.log)" = 2
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=225s
cd ..
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" standalone/;done
python3 patch.py ../ma2634/src/zeros3.go standalone/zeros3.go
cp ../ma2601/original/zeros3_df88_test.go ../ma2600/ma2600_test.go ../ma2637/ma2637_test.go standalone/
gofmt -w standalone/zeros3.go
git hash-object standalone/zeros3.go >raw/standalone-engine.blob
cd standalone
export AUDIT_INPUT_KEY="$(go version);$(sha256sum {zeros3,zeros3_df88_test,ma2600_test,ma2637_test}.go);$GOMAXPROCS"
run_phase standalone ../raw/standalone.log go test -short -v -run '^(TestMA2600NativeDestinationProjection|TestMA2637NativeReplicaPreservesNewerGeneration|TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack)$' -count=1 -timeout=205s
printf '0\n' >../run.exit
