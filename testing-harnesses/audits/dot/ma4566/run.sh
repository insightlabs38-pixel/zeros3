#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df119120/upstream/zeros3.go"
test "$(git hash-object "$base")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4566/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .33 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4566/{stock,candidate,raw}
cp "$base" ma4566/stock/zeros3.go
python3 ma4566/generate.py "$base" ma4566/candidate/zeros3.go
for arm in stock candidate;do (
 cp ma4566/check.go "ma4566/$arm/check_test.go"
 cd "ma4566/$arm";gofmt -w zeros3.go check_test.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go check_test.go)"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="$arm-$p"
  run_phase "$phase" "../raw/$phase.log" go test "${args[@]}" -count=1 -v -run '^TestMA4566SignedRepairManifest$' zeros3.go check_test.go
 done
);done
printf '0\n' >ma4566/run.exit
