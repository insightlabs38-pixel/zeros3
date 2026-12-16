#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4290/run.exit)" = 0
test "$(cat ma4270/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(git hash-object ma4290/src/zeros3.go)" = "$(cat ma4290/raw/engine.blob)"
test ! -f ma4298/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4298/{src,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4298/src/;done
rm -f ma4298/src/zeros3.go
cp ma4290/src/zeros3.go ma4298/src/zeros3.go
cp ma4298/heap_test.go ma4298/src/zeros3_ma4298_heap_test.go
python3 ma4270/make-fixtures.py >&2
export ZEROS3_MA4298_ROOT="$PWD/ma4270"
cd ma4298/src
gofmt -w zeros3_ma4298_heap_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go zeros3_ma4298_heap_test.go ../../ma4270/fixture.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
targets='^TestMA4298RootCacheHeap$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=510s
for p in focus race;do
 grep -q 'MA4298 exact packed and dense signature/cache controls' "../raw/$p.log"
 ! grep -q '^--- SKIP: TestMA4298' "../raw/$p.log"
done
test "$(grep -c 'MA4298 heap' ../raw/focus.log)" = 64
test "$(grep -c 'MA4298 heap' ../raw/race.log)" = 16
printf '0\n' >../run.exit
