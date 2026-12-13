#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2547/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2547/extract.py ma2508/tmp/base/zeros3.go ma2547/tmp/types.go
cp ma2547/flatten_test.go ma2547/tmp/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2547/tmp/*.go)"
(cd ma2547;run_phase method raw/method.log go test -v -run '^TestMA2547Flatten$' -benchtime=45ms -count=1 -timeout=90s tmp/*.go)
test "$(grep -c 'MA2547 lane=' ma2547/raw/method.log)" = 60
printf '0\n' >ma2547/run.exit
