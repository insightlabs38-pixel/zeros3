#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3244/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3227 ma3230 ma3239;do test "$(cat "$stage/run.exit")" = 0;done
test "$(git hash-object ma3211/src/zeros3.go)" = "$(cat ma3211/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3244/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3244/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3244/src/$n";done
if test -L ma3244/src/zeros3.go;then test "$(readlink ma3244/src/zeros3.go)" = "$r/ma3211/src/zeros3.go";unlink ma3244/src/zeros3.go;fi
cp "$r/ma3211/src/zeros3.go" ma3244/src/zeros3.go
python3 ma3227/instrument.py ma3224/ma3224_test.go ma3244/src/audit_compact_roster_test.go
cp ma3227/ma3227_test.go ma3244/src/audit_split_roster_test.go
cp ma3230/ma3230_test.go ma3244/src/audit_timestamp_arena_test.go
python3 ma3244/instrument.py ma3239/ma3239_test.go ma3244/src/audit_detached_overlay_test.go
cp ma3244/ma3244_test.go ma3244/src/audit_fused_capture_test.go
cp ma3216/ma3216_test.go ma3244/src/audit_live_roster_test.go
python3 ma3216/input.py "$r" "$r/ma3244/tmp/input.json"
export MA3216_INPUT="$r/ma3244/tmp/input.json"
cd ma3244/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go "$MA3216_INPUT");$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestMA3244' -count=1 -timeout=320s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA3244' -benchmem -count=3 -benchtime=80ms -timeout=230s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3244' -count=1 -timeout=260s
for p in focus race;do test "$(grep -c 'MA3244 exact pages=360' "../raw/$p.log")" = 2;done
printf '0\n' >../run.exit
