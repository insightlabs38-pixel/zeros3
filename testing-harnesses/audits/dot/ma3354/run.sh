#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3354/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p ma3354/{src,tmp,raw}
test "$(cat ma3335/run.exit)" = 0; cp ma3335/raw/owner.log ma3354/raw/owner.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3354/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3335/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3354/src/;done
python3 ma3354/generate.py ma3335/upstream/zeros3.go ma3354/src/zeros3.go
cp ma3354/ma3354_test.go ma3354/src/audit_prefetch_scratch_test.go
cd ma3354/src
gofmt -w zeros3.go audit_prefetch_scratch_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3335/owner-root.json zeros3.go audit_prefetch_scratch_test.go);$GOMAXPROCS"
targets='^(TestMA3354ConcurrentGeneration|TestMA3354CheckpointPrice)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=230s
run_phase race ../raw/race.log go test -short -race -v -run "^TestMA3354ConcurrentGeneration$" -count=1 -timeout=280s
test "$(grep -c 'MA3354 exact' ../raw/focus.log)" = 2
test "$(grep -c 'MA3354 exact' ../raw/race.log)" = 1
printf '0\n' >../run.exit
