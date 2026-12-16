#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4532/run.exit || exit 0
test "$(cat ma4528/run.exit)" = 0
test "$(git hash-object ma4528/src/zeros3.go)" = "$(cat ma4528/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4532/{raw,stock,candidate}
cp "$base" ma4532/stock/zeros3.go
cp ma4528/src/zeros3.go ma4532/candidate/zeros3.go
for p in stock candidate;do
 cp "$root/ma4532/check.go" "$root/ma4532/$p/shape_test.go"
 cd "$root/ma4532/$p"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go)"
 run_phase "$p" "../raw/$p.log" go test -count=1 -v -run '^TestMA4532RetainedRootQueueMemory$' zeros3.go shape_test.go
done
printf '0\n' >../run.exit
