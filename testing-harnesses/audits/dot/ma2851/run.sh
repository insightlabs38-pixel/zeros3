#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2851/run.exit || exit 0
sha256sum -c ma2777/raw/archive-input.sha256
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export MA2777_ARCHIVES="$r/lr803/fixture"
export TMPDIR="$r/ma2851/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2851/src/;done
python3 ma2849/generate.py ma2667/stage/baseline.go ma2851/tmp/column.go
python3 ma2851/clip.py ma2851/tmp/column.go ma2851/src/zeros3.go
gofmt -w ma2851/src/zeros3.go
cp ma2848/descriptor_test.go ma2849/lifetime_test.go ma2851/alias_test.go ma2851/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2851/src/{zeros3.go,descriptor_test.go,lifetime_test.go,alias_test.go})"
(cd ma2851/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2851/tmp/runner ma2851/run.sh)"
core='TestMA2851RetiredBranchDoesNotShareTail|TestMA2849SiblingsAndReplace|TestB4OldReadersSurviveRetirement|TestB4DeadDigestReusedDuringPass|TestP1C_ReadersNeverSeeMissingOffsetsAcrossSeal'
(cd ma2851/src
 run_phase focus ../raw/focus.log env MA2849_MODE=column ../tmp/runner -test.v -test.run "^($core)$" -test.timeout=160s
 run_phase race ../raw/race.log env MA2849_MODE=column go test -race -short -v -run "^($core)$" -count=1 -timeout=270s
)
printf '0\n' >ma2851/run.exit
