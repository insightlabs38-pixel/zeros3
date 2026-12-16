#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4254/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4268/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
audit="$PWD"
mkdir -p ma4268/{tail128,tail256,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
export ZEROS3_MA4254_DIR="$PWD/ma4196" ZEROS3_MA4254_STORES="$(cat ma4254/tmp/current-store)"
[[ "$ZEROS3_MA4254_STORES" == "$audit/ma4254/tmp/frozen."* ]]
test -s "$ZEROS3_MA4254_STORES/pythia.record.sha256"
test -s "$ZEROS3_MA4254_STORES/olmo.record.sha256"
for arm in stock carry;do
 test -x ma4254/tmp/$arm.test
 test "$(sha256sum ma4254/tmp/$arm.test|cut -d' ' -f1)" = "$(cat ma4254/raw/native-$arm.log.native-$arm-artifact.sha256)"
done
python3 ma4254/generate.py ma3984/upstream/zeros3.go "$tmp/precursor.go"
gofmt -w "$tmp/precursor.go"
for size in 128 256;do
 arm=tail$size
 for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "ma4268/$arm/";done
 cp ma4254/carry/zeros3_ma4254_fixture_test.go ma4268/$arm/
 cp ma4254/carry/zeros3_ma4254_bench_test.go ma4268/$arm/
 python3 ma4268/generate.py "$tmp/precursor.go" "$tmp/$arm.go" "$((size<<10))"
 gofmt -w "$tmp/$arm.go"
 ( cd "ma4268/$arm"; . ../../run-tools/stamp-df108-clean.sh; audit_df108_stamp "$tmp/$arm.go" zeros3.go )
done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3984/owner-root.json ma4268/{tail128,tail256}/zeros3.go ma4254/carry/zeros3_ma4254_*_test.go ma4196/manifest.json);$GOMAXPROCS;$(sha256sum "$ZEROS3_MA4254_STORES"/*.record.sha256|cut -d' ' -f1);$(sha256sum ma4254/tmp/{stock,carry}.test|cut -d' ' -f1);fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" run-tools/go-fixture-test.sh | cut -d' ' -f1)"
for arm in tail128 tail256;do
 (cd "ma4268/$arm"; run_executable_phase "native-$arm" "../raw/native-$arm.log" "../tmp/$arm.test" bash ../../run-tools/go-fixture-test.sh -c -o "../tmp/$arm.test")
done
for round in 1 2 3;do
 case "$round" in
  1) arms=(stock tail128 carry tail256);;
  2) arms=(tail256 carry tail128 stock);;
  3) arms=(carry stock tail256 tail128);;
 esac
 for arm in "${arms[@]}";do
  case "$arm" in stock|carry) exe=ma4254/tmp/$arm.test;; *)exe=ma4268/tmp/$arm.test;;esac
  run_phase "r$round-$arm" "ma4268/raw/r$round-$arm.log" "$exe" -test.short -test.v -test.run '^TestMA4254Replay$' -test.count 1 -test.timeout 480s
  test "$(grep -c 'MA4254 replay' "ma4268/raw/r$round-$arm.log")" = 44
  test "$(grep -c 'MA4254 retain' "ma4268/raw/r$round-$arm.log")" = 12
 done
done
for arm in tail128 tail256;do
 (cd "ma4268/$arm"; run_executable_phase "native-race-$arm" "../raw/native-race-$arm.log" "../tmp/$arm-race.test" bash ../../run-tools/go-fixture-test.sh -race -c -o "../tmp/$arm-race.test")
 run_phase "race-$arm" "ma4268/raw/race-$arm.log" "ma4268/tmp/$arm-race.test" -test.short -test.v -test.run '^TestMA4254Replay$' -test.count 1 -test.timeout 480s
 test "$(grep -c 'MA4254 replay' "ma4268/raw/race-$arm.log")" = 44
done
printf '0\n' >ma4268/run.exit
