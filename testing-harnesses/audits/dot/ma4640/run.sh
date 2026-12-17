#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df119120/upstream/zeros3.go"
test "$(git hash-object "$base")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4640/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .33 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4640/{stock,candidate,raw}
cp "$base" ma4640/stock/zeros3.go
python3 ma4582/prepare.py ma4570/check.go ma4640/stock/reference.input
python3 ma4606/prepare.py ma4640/stock/reference.input ma4640/stock/coalescing.input; python3 ma4640/prepare.py ma4640/stock/coalescing.input ma4640/stock/check_test.go
cd ma4640/stock
gofmt -w check_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go check_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4640PacedParity$' zeros3.go check_test.go
done
printf '0\n' >../run.exit
