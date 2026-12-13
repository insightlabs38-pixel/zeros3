#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2573/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
python3 ma2573/generate.py "$base" ma2573/tmp/cover.go
cp ma2573/cover_test.go ma2573/tmp/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2573/tmp/*.go lr735/raw/archives.sha256);$GOMAXPROCS;$GOGC"
src="$PWD/lr735/fixture"
cd ma2573
MA2573_ARCHIVE="$src/cmake-4.3.6.tar.gz" run_phase cmake raw/cmake.log go test -v -run '^TestMA2573RepeatedCover$' -count=1 -timeout=210s tmp/*.go
MA2573_ARCHIVE="$src/curl-8.24.0.tar.gz" run_phase curl raw/curl.log go test -v -run '^TestMA2573RepeatedCover$' -count=1 -timeout=210s tmp/*.go
test "$(grep -h -c 'MA2573 arm=' raw/{cmake,curl}.log|xargs)" = "12 12"
printf '0\n' >run.exit
