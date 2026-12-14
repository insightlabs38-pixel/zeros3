#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3262/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3259/run.exit)" = 0
test "$(cat ma3248/run.exit)" = 0
test "$(cat ma3238/run.exit)" = 0
test "$(git hash-object ma3259/upstream/zeros3.go)" = aa73397937384e88f2646b2417ef8ce3327ffb0d
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3262/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3262/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3262/src/$n";done
test ! -L ma3262/src/zeros3.go
python3 ma3248/generate.py ma3259/upstream/zeros3.go ma3262/src/zeros3.go
python3 ma3262/build-tests.py ma3248/ma3248_test.go ma3240/ma3240_test.go ma3247/ma3247_test.go ma3262/src/audit_reach_upload_test.go
cp ma3262/ma3262_edges_test.go ma3262/src/
cp ma3238/ma3238_test.go ma3262/src/audit_reach_maintenance_test.go
cd ma3262/src
gofmt -w zeros3.go audit_*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestMA3262' -count=1 -timeout=250s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA3262' -benchmem -count=3 -benchtime=60ms -timeout=240s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3262' -count=1 -timeout=260s
for p in focus race;do test "$(grep -c 'MA3262 exact mixed' "../raw/$p.log")" = 4;test "$(grep -c 'MA3262 exact edge' "../raw/$p.log")" = 2;grep -q 'MA3238 exact physical-before' "../raw/$p.log";done
printf '0\n' >../run.exit
