#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
if [[ ! -f ma3984/run.exit ]];then bash ma3984/run.sh;fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(cat ma3984/run.exit)" = 0
test ! -f ma4008/run.exit || exit 0
test "$(cat ma3986/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4008/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4008/src/;done
python3 ma4008/generate.py ma3984/upstream/zeros3.go ma4008/src/zeros3.go
cp ma4008/ma4008_test.go ma4008/src/audit_history_prune_typed_test.go
f=testing-harnesses/z4/testdata/a4-managed/lab-managed.json.gz
test "$(git hash-object "ma3984/upstream/$f")" = 835450741963d83580c19775d3ae8c379cb5f082
mkdir -p "ma4008/src/$(dirname "$f")"
ln -sfn "$PWD/ma3984/upstream/$f" "ma4008/src/$f"
cd ma4008/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
race_targets='^Test(MA4008SpoolPackedRuns|MA4008SpoolSectionShort|DF111SpoolSpill|MA4008ManagedBoth)$'
targets='^Test(MA4008SpoolPackedRuns|MA4008SpoolSectionShort|DF111SpoolSpill|MA4008ManagedBoth)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA4008_RACE=1 bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4008 exact' "../raw/$p.log")" = 5;done
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 4
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 4

printf '0\n' >../run.exit
