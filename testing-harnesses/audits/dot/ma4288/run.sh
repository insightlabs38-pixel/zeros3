#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4270/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4288/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4288/{src,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4288/src/;done
python3 ma4270/make-fixtures.py
python3 ma4288/make-fixtures.py
python3 ma4288/generate.py ma3984/upstream/zeros3.go ma4288/src/zeros3.go ma4288/src/zeros3_ma4288_stock_test.go ma4270/generate.py
cp ma4288/borrow_test.go ma4288/src/zeros3_ma4288_borrow_test.go
export ZEROS3_MA4288_ROOT="$PWD"
cd ma4288/src
gofmt -w zeros3.go zeros3_ma4288_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go zeros3_ma4288_*_test.go ../../ma4110/manifest.json ../../ma4270/fixture.json ../fixture.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
targets='^TestMA4288OpaqueDirectView$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=410s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=510s
for p in focus race;do
 test "$(grep -c 'MA4288 exact' "../raw/$p.log")" = 3
 test "$(grep -c 'MA4288 exact .*direct=true' "../raw/$p.log")" = 2
 ! grep -q '^--- SKIP: TestMA4288' "../raw/$p.log"
done
test "$(grep -c 'MA4288 signed' ../raw/focus.log)" = 48
test "$(grep -c 'MA4288 signed' ../raw/race.log)" = 6
printf '0\n' >../run.exit
