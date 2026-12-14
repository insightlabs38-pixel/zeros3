#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3223/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3211/run.exit)" = 0
test "$(git hash-object ma3211/src/zeros3.go)" = "$(cat ma3211/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3223/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3223/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3223/src/$n";done
test ! -L ma3223/src/zeros3.go
cp "$r/ma3211/src/zeros3.go" ma3223/src/zeros3.go
cp ma3223/ma3223_test.go ma3223/src/audit_retained_roster_test.go
cd ma3223/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestMA3223' -count=1 -timeout=320s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3223DetachedHeaderExact$' -count=1 -timeout=260s
test "$(grep -c 'MA3223_RESULT' ../raw/focus.log)" = 9
for f in focus race;do grep -q 'MA3223 exact displayed rows=4' "../raw/$f.log";done
printf '0\n' >../run.exit
