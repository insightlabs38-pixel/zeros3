#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2535/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735;sha256sum -c raw/references.sha256)
python3 lr744/extract.py ma2508/tmp/base/zeros3.go ma2535/tmp/types.go
cp lr744/describe_test.go ma2535/tmp/
cp ma2535/roster_test.go ma2535/tmp/
cp ma2519/reply_test.go ma2535/tmp/
ls lr735/tmp/curl-8.24.0*refs 
export LR744_REFS="$PWD/lr735/tmp" AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2535/tmp/*.go lr735/raw/references.sha256)"
(cd ma2535;run_phase method raw/method.log go test -v -run '^TestMA2535ExactRosterReuse$' -benchtime=40ms -count=1 -timeout=90s tmp/*.go)
test "$(grep -c 'MA2535 lane=' ma2535/raw/method.log)" = 60
printf '0\n' >ma2535/run.exit
