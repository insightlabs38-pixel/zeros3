#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4424/run.exit || exit 0
test "$(cat ma4406/run.exit)" = 0
test "$(cat ma4418/run.exit)" = 0
test "$(git hash-object ma4406/src/zeros3.go)" = "$(cat ma4406/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4424/src ma4424/raw
tmp="$(mktemp -d /tmp/zs-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
cp ma4418/src/{zeros3.go,stock_test.go,shape_test.go,helpers_test.go} ma4424/src/
python3 ma4424/generate.py ma4424/src/shape_test.go
cd ma4424/src;gofmt -w shape_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go helpers_test.go stock_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run "TestMA4424(Carried|Retired)$" -v zeros3.go shape_test.go helpers_test.go stock_test.go
 test "$(grep -c "MA4424 exact signed remote reads after retry" "../raw/$p.log")" = 2
 grep -q "MA4424 exact signed reads before retry: maint-carried" "../raw/$p.log"
 grep -q "MA4424 exact signed reads before retry: maint-retired" "../raw/$p.log"
done
printf '0\n' >../run.exit
