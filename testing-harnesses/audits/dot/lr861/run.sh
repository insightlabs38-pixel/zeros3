#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f lr861/run.exit || exit 0
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOPROXY=off GOSUMDB=off
(cd lr737/fixture; sha256sum -c ../raw/archives.sha256)
sha256sum -c lr861/fixtures.sha256
python3 lr861/generate.py ma3121/upstream/zeros3.go lr861/tmp/gear.go
cp lr861/screen.go lr861/tmp/
cd lr861/tmp
export AUDIT_INPUT_KEY="$(go version);$(sha256sum gear.go screen.go ../fixtures.sha256 ../../lr737/raw/archives.sha256);$GOMAXPROCS"
run_phase replay ../raw/replay.json go run gear.go screen.go "$r"
grep -q '"exact_gate_cases": 16384' ../raw/replay.json
printf '0\n' >../run.exit
