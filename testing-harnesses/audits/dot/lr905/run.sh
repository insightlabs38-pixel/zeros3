#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr905/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3306/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p lr905/{src,tmp,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1900000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr905/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr905/src/;done
cp "$owner" lr905/src/zeros3.go
cp lr905/txn_test.go lr905/src/audit_unit_cost_test.go
cd lr905/src
gofmt -w zeros3.go audit_unit_cost_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../run.sh zeros3.go audit_unit_cost_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR905NativeDuplicateRecoveryBytes$' -count=1 -timeout=240s
run_phase race ../raw/race.log go test -short -race -v -run '^TestLR905NativeDuplicateRecoveryBytes$' -count=1 -timeout=270s
test "$(grep -c 'LR905 exact' ../raw/focus.log)" = 2
test "$(grep -c 'LR905 exact' ../raw/race.log)" = 2
printf '0\n' >../run.exit
