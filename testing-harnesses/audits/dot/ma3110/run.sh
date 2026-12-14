#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3110/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3110/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3110/src/;done
test ! -L ma3110/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(cat ma3108/run.exit)" = 0
python3 ma3108/generate.py ma3044/upstream/zeros3.go ma3110/tmp/projected.go
python3 ma3110/generate.py ma3110/tmp/projected.go ma3110/src/zeros3.go
cp ma3110/pinned_test.go ma3110/src/audit_pinned_test.go
gofmt -w ma3110/src/audit_pinned_test.go
cd ma3110/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_pinned_test.go);$GOMAXPROCS"
targets='^(TestMA3110PinnedHistoryGeneration|TestDF68ListObjectsV2MatchesIncumbent)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -timeout=700s -count=3
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -timeout=880s -count=3
for p in focus race;do
 test "$(grep -c 'MA3110 exact retained archive and successor' "../raw/$p.log")" = 3
done
printf '0\n' >../run.exit
