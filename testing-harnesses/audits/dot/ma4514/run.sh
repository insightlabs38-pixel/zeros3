#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4514/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4514_TRACE="$root/lr1092/raw/segments.jsonl" MA4514_LAB="$root/lr1086/fixtures" MA4514_REAL="$root/lr1102/fixtures"
mkdir -p ma4514/raw
python3 ma4490/manifest.py lr1086/raw/files.jsonl "$MA4514_LAB" >/dev/null
python3 ma4490/manifest.py lr1102/raw/files.jsonl "$MA4514_REAL" >/dev/null
cd ma4514
export AUDIT_INPUT_KEY="$(go version);$(sha256sum scout.go scout_test.go "$MA4514_TRACE" ../lr1086/raw/files.jsonl ../lr1102/raw/files.jsonl)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4514NativeLocator$' scout.go scout_test.go
done
printf '0\n' >run.exit
