#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4512/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4512/{src,raw,stores}
export MA4490_PHYS_ROOT="$root/ma4512/stores" MA4490_MANIFEST="$root/ma4512/raw/manifest.json"
python3 ma4490/manifest.py lr1102/raw/files.jsonl lr1102/fixtures >"$MA4490_MANIFEST"
cp owner-df117118/upstream/zeros3.go ma4512/src/zeros3.go
python3 ma4490/prepare.py ma4450/check.go ma4512/src/shape_test.go
sed -i 's/TestMA4490CrossFormatActualRetention/TestMA4512PublicHoldoutRetention/;s/MA4490 fs=/MA4512 fs=/' ma4512/src/shape_test.go
cd ma4512/src;gofmt -w shape_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go ../../lr1102/raw/files.jsonl)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4512PublicHoldoutRetention$' zeros3.go shape_test.go
done
printf '0\n' >../run.exit
