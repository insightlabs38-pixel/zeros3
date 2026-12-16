#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4526/run.exit || exit 0
test "$(cat ma4522/run.exit)" = 0
test "$(git hash-object ma4522/src/zeros3.go)" = "$(cat ma4522/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4518_FIXTURE="$root/lr1102/fixtures" MA4520_ROOT="$root/ma4526/stores"
mkdir -p ma4526/{stock,candidate,raw,stores}
python3 ma4490/manifest.py lr1102/raw/files.jsonl "$MA4518_FIXTURE" >/dev/null
cp "$base" ma4526/stock/zeros3.go
cp ma4522/src/zeros3.go ma4526/candidate/zeros3.go
python3 ma4526/prepare.py ma4520/check.go ma4526/check.generated.go
for a in stock candidate;do
 cp ma4514/scout.go ma4526/"$a"/scout.go
 cp ma4494/check.go ma4526/"$a"/geometry_test.go
 cp ma4526/check.generated.go ma4526/"$a"/shape_test.go
 ( cd ma4526/"$a";gofmt -w shape_test.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go scout.go geometry_test.go shape_test.go)"
 run_executable_phase "$a-bin" "../raw/$a-build.log" "../$a.bin" go test -c -o "../$a.bin" zeros3.go scout.go geometry_test.go shape_test.go )
done
cd ma4526
export AUDIT_INPUT_KEY="$(go version);$(sha256sum stock.bin candidate.bin ../lr1102/raw/files.jsonl)"
for i in 1 2 3 4 5;do
 for label in control-a candidate control-b;do
  arm=stock;if [[ "$label" == candidate ]];then arm=candidate;fi
  run_phase "$label-$i" "raw/$label-$i.log" "./$arm.bin" -test.run '^TestMA4526WarmFlatSignedReplay$' -test.count=1 -test.v
  grep -q 'MA4526 timed_ranges=384' "raw/$label-$i.log"
 done
done
printf '0\n' >run.exit
