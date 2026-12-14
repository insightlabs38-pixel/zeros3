#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3225/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3221/run.exit)" = 0
test "$(git hash-object ma3211/src/zeros3.go)" = "$(cat ma3211/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3225/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3225/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3225/src/$n";done
test ! -L ma3225/src/zeros3.go
python3 ma3225/generate.py ma3221/src/zeros3.go ma3225/src/zeros3.go
cp ma3225/ma3225_test.go ma3225/src/audit_expiry_contention_test.go
cd ma3225/src
gofmt -w zeros3.go audit_expiry_contention_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestMA3225' -count=1 -timeout=250s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3225' -count=1 -timeout=260s
test "$(grep -c 'MA3225 delay_ns=' ../raw/focus.log)" = 32
test "$(grep -c 'MA3225 delay_ns=' ../raw/race.log)" = 8
for p in focus race;do test "$(grep -c 'MA3225 exact cancel' "../raw/$p.log")" = 3;done
printf '0\n' >../run.exit
