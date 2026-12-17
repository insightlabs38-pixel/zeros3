#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4556/run.exit || exit 0
test "$(cat ma4554/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4544_ROOT="$root/ma4556/stores"
mkdir -p ma4556/{stock,compact,raw,stores}
python3 ma4556/charge-probe.py "$base" ma4556/stock/zeros3.go
patch --batch -o ma4556/compact/zeros3.go "$base" ma4554/candidate-compact-read-index.patch
test "$(git hash-object ma4556/compact/zeros3.go)" = "$(cat ma4554/raw/engine.blob)"
for arm in stock compact;do (
 python3 ma4556/prepare.py ma4544/check.go "ma4556/$arm/knee_test.go" "$arm"
 cd "ma4556/$arm";gofmt -w knee_test.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go knee_test.go)"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="$arm-$p"
  run_phase "$phase" "../raw/$phase.log" go test "${args[@]}" -count=1 -v -run '^TestMA4556CacheKnee$' zeros3.go knee_test.go
 done
);done
printf '0\n' >ma4556/run.exit
