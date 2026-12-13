#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr760/run.exit ]||exit 0
test "$(cat lr759/run.exit)" = 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
python3 lr758/extract.py "$base" lr760/tmp/scanner.go
cp lr757/gear_test.go lr758/stream_test.go lr759/pipeline_test.go lr760/pressure_test.go lr760/tmp/
export LR760_BIG="$PWD/lr760/tmp/cmake.tar" LR760_SMALL="$PWD/lr760/tmp/curl.tar"
trap 'rm -f -- "$LR760_BIG" "$LR760_SMALL"' EXIT
gzip -dc lr735/fixture/cmake-4.3.6.tar.gz >"$LR760_BIG"
gzip -dc lr735/fixture/curl-8.24.0.tar.gz >"$LR760_SMALL"
for p in 1 2 4;do
 export GOMAXPROCS="$p"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr760/tmp/*.go lr735/raw/archives.sha256);$GOMAXPROCS"
 run_phase "p$p" "lr760/raw/p$p.log" go test -v -run '^TestLR760CompetingScans$' -count=1 -timeout=160s lr760/tmp/*.go
 test "$(grep -c 'LR760 procs=' "lr760/raw/p$p.log")" = 60
done
printf '0\n' >lr760/run.exit
