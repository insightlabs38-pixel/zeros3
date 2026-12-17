#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4560/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4560/{stock,candidate,raw}
cp "$base" ma4560/stock/zeros3.go
python3 ma4560/generate.py "$base" ma4560/candidate/zeros3.go
for arm in stock candidate;do (
 cp ma4560/check.go "ma4560/$arm/check_test.go"
 cd "ma4560/$arm";gofmt -w zeros3.go check_test.go
 export MA4560_ALT=0
 if [[ "$arm" == candidate ]];then export MA4560_ALT=1;fi
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go check_test.go);$MA4560_ALT"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="$arm-$p"
  run_phase "$phase" "../raw/$phase.log" go test "${args[@]}" -count=1 -v -run '^TestMA4560WarmRejectedAhead$' zeros3.go check_test.go
 done
);done
printf '0\n' >ma4560/run.exit
