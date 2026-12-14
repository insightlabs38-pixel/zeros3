#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3214/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3211/run.exit)" = 0
test "$(git hash-object ma3211/src/zeros3.go)" = "$(cat ma3211/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2400000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3214/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3214/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3214/src/$n";done
test ! -L ma3214/src/zeros3.go
python3 ma3214/generate.py ma3211/src/zeros3.go ma3214/src/zeros3.go
cp ma3211/src/audit_multipart_part_test.go ma3214/src/audit_multipart_part_test.go
cp ma3214/ma3214_test.go ma3214/src/audit_signed_part_pressure_test.go
cd ma3214/src
gofmt -w zeros3.go audit_signed_part_pressure_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestMA3214SignedPartPressure$' -count=1 -timeout=300s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3214SignedPartPressure$' -count=1 -timeout=260s
grep 'MA3214 interval' ../raw/focus.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 36
test "$(grep -c 'MA3214 interval' ../raw/race.log)" = 12
printf '0\n' >../run.exit
