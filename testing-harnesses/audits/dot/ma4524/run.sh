#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4524/run.exit || exit 0
test "$(cat ma4522/run.exit)" = 0
test "$(git hash-object ma4522/src/zeros3.go)" = "$(cat ma4522/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4524/{src,raw}
python3 ma4524/prepare.py ma4522/src/zeros3.go ma4524/src/zeros3.go
cp ma4522/offset_test.go ma4524/src/offset_test.go
cp ma4494/check.go ma4524/src/geometry_test.go
cp ma4524/cold_test.go ma4524/src/cold_test.go
cd ma4524/src;gofmt -w zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ./*_test.go)"
run_phase focus ../raw/focus.log go test -count=1 -run '^TestMA4524ColdConstruction$' -v zeros3.go *_test.go
printf '0\n' >../run.exit
