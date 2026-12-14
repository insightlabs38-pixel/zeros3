#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3267/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3259/run.exit)" = 0
test "$(cat ma3262/run.exit)" = 0
test "$(cat ma3238/run.exit)" = 0
test "$(git hash-object ma3259/upstream/zeros3.go)" = aa73397937384e88f2646b2417ef8ce3327ffb0d
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3267/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3267/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3267/src/$n";done
test ! -L ma3267/src/zeros3.go
python3 ma3267/generate.py ma3259/upstream/zeros3.go ma3267/src/zeros3.go
cp ma3262/src/audit_reach_inputs_test.go ma3267/src/audit_reach_inputs_test.go
cp ma3267/ma3267_test.go ma3267/src/audit_capture_density_test.go
cp ma3238/ma3238_test.go ma3267/src/audit_shared_root_lifecycle_test.go
cd ma3267/src
gofmt -w zeros3.go audit_*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^(TestMA3267RootCaptureKeepsAllVisibleSessions|TestMA3238ActualLooseExpiryReclaim)$' -count=1 -timeout=250s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA3267' -benchmem -count=3 -benchtime=60ms -timeout=240s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA3267RootCaptureKeepsAllVisibleSessions|TestMA3238ActualLooseExpiryReclaim)$' -count=1 -timeout=260s
for p in focus race;do
 grep -q 'MA3267 exact current' "../raw/$p.log"
 grep -q 'MA3238 exact physical-before' "../raw/$p.log"
done
printf '0\n' >../run.exit
