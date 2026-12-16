#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4518/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4518_FIXTURE="$root/lr1102/fixtures"
mkdir -p ma4518/{raw,src}
python3 ma4490/manifest.py lr1102/raw/files.jsonl "$MA4518_FIXTURE" >/dev/null
cp owner-df117118/upstream/zeros3.go ma4518/src/zeros3.go
cp ma4514/scout.go ma4518/src/scout.go
cp ma4518/check.go ma4518/src/shape_test.go
cp ma4494/check.go ma4518/src/geometry_test.go
cd ma4518/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go scout.go shape_test.go geometry_test.go ../../lr1102/raw/files.jsonl)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4518BoundedRecipeTree$' zeros3.go scout.go shape_test.go geometry_test.go
done
printf '0\n' >../run.exit
