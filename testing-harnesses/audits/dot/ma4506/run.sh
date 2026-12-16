#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4506/run.exit || exit 0
test "$(cat ma4496/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2050000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4488_FILE="$root/lr1080/fixtures/wide-512.vortex"
mkdir -p ma4506/{raw,src}
cp owner-df117118/upstream/zeros3.go ma4506/src/zeros3.go
python3 ma4506/prepare.py ma4496/check.go lr1100/raw/model.json ma4506/src/pace_test.go
cp ma4488/check.go ma4506/src/shape_test.go
cd ma4506/src;gofmt -w pace_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go pace_test.go "$MA4488_FILE" ../../lr1100/raw/model.json)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4506WaRPPlan$' zeros3.go shape_test.go pace_test.go
done
printf '0\n' >../run.exit
