#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4516/run.exit || exit 0
test "$(cat ma4504/run.exit)" = 0
test "$(cat ma4514/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4494_FILES="$root/lr1102/fixtures" MA4504_PHYS_ROOT="$root/ma4516/stores"
mkdir -p ma4516/{raw,src,stores}
python3 ma4490/manifest.py lr1102/raw/files.jsonl "$MA4494_FILES" >/dev/null
cp owner-df117118/upstream/zeros3.go ma4516/src/zeros3.go
cp ma4514/scout.go ma4516/src/scout.go
python3 ma4504/prepare.py ma4494/check.go ma4516/src/precursor.go
(cd ma4516/src;gofmt -w precursor.go)
python3 ma4516/prepare.py ma4516/src/{precursor.go,shape_test.go}
cd ma4516/src;gofmt -w shape_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go scout.go shape_test.go ../../lr1102/raw/files.jsonl)"
for p in focus race;do
 args=();pat='^TestMA4516RealCorpusPhysicalPacking$'
 if [[ "$p" == race ]];then args+=(-race);else
  for k in 0 2048 4096;do grep -q -- "PASS: TestMA4516RealCorpusPhysicalPacking/$k " ../raw/focus-v0.partial.log;done
  pat='^TestMA4516RealCorpusPhysicalPacking$/^1024$'
 fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run "$pat" zeros3.go scout.go shape_test.go
done
printf '0\n' >../run.exit
