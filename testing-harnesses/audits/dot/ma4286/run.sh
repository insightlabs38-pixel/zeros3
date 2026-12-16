#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4254/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4286/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4286/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
export ZEROS3_MA4254_DIR="$PWD/ma4196" ZEROS3_MA4254_STORES="$(cat ma4254/tmp/current-store)"
test -s "$ZEROS3_MA4254_STORES/pythia.record.sha256"
test -s "$ZEROS3_MA4254_STORES/olmo.record.sha256"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4286/src/;done
python3 ma4286/generate.py ma3984/upstream/zeros3.go ma4286/src/zeros3.go ma4286/src/zeros3_ma4286_stock_test.go
cp ma4254/carry/zeros3_ma4254_{fixture,bench}_test.go ma4286/src/
cp ma4286/residual_test.go ma4286/src/zeros3_ma4286_residual_test.go
cd ma4286/src
gofmt -w zeros3.go zeros3_ma4286_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go zeros3_ma42*test.go ../../ma4196/manifest.json);$GOMAXPROCS;$(sha256sum "$ZEROS3_MA4254_STORES"/*.record.sha256|cut -d' ' -f1);fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
run_executable_phase native ../raw/native.log ../tmp/fixture.test bash ../../run-tools/go-fixture-test.sh -c -o ../tmp/fixture.test
run_executable_phase race-bin ../raw/race-bin.log ../tmp/fixture-race.test bash ../../run-tools/go-fixture-test.sh -race -c -o ../tmp/fixture-race.test
targets='^TestMA4286(ResidualModes|WindowMix)$'
run_phase focus ../raw/focus.log ../tmp/fixture.test -test.short -test.v -test.run "$targets" -test.count 1 -test.timeout 380s
run_phase race ../raw/race.log env ZEROS3_MA4286_MODE=3 ../tmp/fixture-race.test -test.short -test.v -test.run "^Test(MA4286(ResidualModes|WindowMix)|MA4254Replay)$" -test.count 1 -test.timeout 560s
for p in focus race;do
 test "$(grep -c 'MA4286 exact' "../raw/$p.log")" = 5
 test "$(grep -c 'MA4286 mix' "../raw/$p.log")" = 2
done
test "$(grep -c 'MA4254 replay' ../raw/race.log)" = 44
test "$(grep -c 'MA4286 direct' ../raw/focus.log)" = 120
test "$(grep -c 'MA4286 direct' ../raw/race.log)" = 20
for round in 1 2 3;do
 case "$round" in 1) modes=(0 1 2 3);; 2) modes=(3 2 1 0);; 3) modes=(1 0 3 2);; esac
 for mode in "${modes[@]}";do
  log="../raw/r$round-m$mode.log"
  run_phase "r$round-m$mode" "$log" env ZEROS3_MA4286_MODE="$mode" ../tmp/fixture.test -test.short -test.v -test.run '^TestMA4254Replay$' -test.count 1 -test.timeout 480s
  test "$(grep -c 'MA4254 replay' "$log")" = 44
 done
done
printf '0\n' >../run.exit
