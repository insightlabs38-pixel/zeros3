#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4502/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2050000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4502/{raw,src,stores}
export MA4490_PHYS_ROOT="$root/ma4502/stores" MA4490_MANIFEST="$root/ma4502/raw/manifest.json"
python ma4502/manifest.py lr1086/fixtures lr1098/fixtures/tail.vortex lr1098/raw/ranges.jsonl >"$MA4490_MANIFEST"
cp owner-df117118/upstream/zeros3.go ma4502/src/zeros3.go
python ma4490/prepare.py ma4450/check.go ma4502/src/base.go
python ma4502/prepare.py ma4502/src/{base.go,shape_test.go}
cd ma4502/src;gofmt -w shape_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go ../../lr1098/fixtures/tail.vortex ../../lr1086/raw/files.jsonl)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4502PhysicalTailLayout$' zeros3.go shape_test.go
done
printf '0\n' >../run.exit
