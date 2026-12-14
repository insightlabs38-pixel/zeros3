#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3135/run.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3135/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3135/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3135/src/$n";done
test ! -L ma3135/src/zeros3.go
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 ma3135/generate.py ma3121/upstream/zeros3.go ma3135/src/zeros3.go
cp ma3135/lookup_test.go ma3135/src/audit_lookup_test.go
export MA3135_FIXTURES="$r"
printf "%s  %s\n" 879678355aba249bff88332d297dae28c606dbd435720faa52d166c2abf15ef4 lr735/fixture/curl-8.24.0.tar.gz | sha256sum -c
cd ma3135/src
gofmt -w zeros3.go audit_lookup_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_lookup_test.go);$GOMAXPROCS"
targets="^(TestMA3135CdcRepeatPricing|TestDF95FirstSearch|TestDF96BackgroundLoadsProbeOnly)$"
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=600s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=750s
for p in focus race;do grep -q 'MA3135 exact native graph arms=4' "../raw/$p.log";done
printf '0\n' >../run.exit
