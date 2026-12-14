#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3106/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3106/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3106/src/;done
test ! -L ma3106/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
python3 ma3106/generate.py ma3044/upstream/zeros3.go ma3106/src/zeros3.go
cp ma3106/persisted_graph_test.go ma3106/src/audit_persisted_graph_test.go
gofmt -w ma3106/src/audit_persisted_graph_test.go
cd ma3106/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_persisted_graph_test.go);$GOMAXPROCS"
targets='^(TestMA3106PersistedHistory|TestDF49GraphMatchesFullScan|TestDF49GraphRebuildsOnBrokenPremise|TestDF49GraphTransientRoots|TestDF49GraphConcurrentWrites|TestDF82.*Graph.*)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -timeout=700s -count=1
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -timeout=880s -count=1
for p in focus race;do
 grep -q 'MA3106 exact persisted graph marks=27' "../raw/$p.log"
 test "$(grep -c MA3106_MARK "../raw/$p.log")" = 27
done
printf '0\n' >../run.exit
