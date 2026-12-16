#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4268/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4278/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4278/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
export ZEROS3_MA4254_DIR="$PWD/ma4196" ZEROS3_MA4254_STORES="$(cat ma4254/tmp/current-store)"
test -s "$ZEROS3_MA4254_STORES/pythia.record.sha256"
test -s "$ZEROS3_MA4254_STORES/olmo.record.sha256"
test "$(sha256sum ma4254/tmp/stock.test|cut -d' ' -f1)" = "$(cat ma4254/raw/native-stock.log.native-stock-artifact.sha256)"
python3 ma4254/generate.py ma3984/upstream/zeros3.go "$tmp/precursor.go"
gofmt -w "$tmp/precursor.go"
python3 ma4268/generate.py "$tmp/precursor.go" "$tmp/tail.go" $((256<<10))
gofmt -w "$tmp/tail.go"
python3 ma4278/generate.py "$tmp/tail.go" "$tmp/unstamped.go"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4278/src/;done
cp ma4254/carry/zeros3_ma4254_{fixture,bench}_test.go ma4278/src/
cp ma4278/lifetime_test.go ma4278/src/zeros3_ma4278_lifetime_test.go
(
cd ma4278/src
gofmt -w "$tmp/unstamped.go" zeros3_ma4278_lifetime_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3984/owner-root.json ma4278/src/zeros3.go ma4278/src/zeros3_ma42*test.go ma4196/manifest.json);$GOMAXPROCS;$(sha256sum "$ZEROS3_MA4254_STORES"/*.record.sha256 ma4254/tmp/stock.test|cut -d' ' -f1);fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" run-tools/go-fixture-test.sh | cut -d' ' -f1)"
(
cd ma4278/src
run_executable_phase native ../raw/native.log ../tmp/carry.test bash ../../run-tools/go-fixture-test.sh -c -o ../tmp/carry.test
run_executable_phase native-race ../raw/native-race.log ../tmp/carry-race.test bash ../../run-tools/go-fixture-test.sh -race -c -o ../tmp/carry-race.test
)
( cd ma4278/src; run_phase producer ../raw/producer.log ../tmp/carry.test -test.short -test.v -test.run '^TestDF45ProducerIdentity$' -test.count 1 -test.timeout 60s )
run_phase focus ma4278/raw/focus.log ma4278/tmp/carry.test -test.short -test.v -test.run '^TestMA4278RequestLifetime$' -test.count 1 -test.timeout 380s
grep -q '^--- PASS: TestDF45ProducerIdentity' ma4278/raw/producer.log
run_phase race ma4278/raw/race.log ma4278/tmp/carry-race.test -test.short -test.v -test.run '^Test(MA4278RequestLifetime|MA4254Replay)$' -test.count 1 -test.timeout 460s
test "$(grep -c 'MA4278 lifetime' ma4278/raw/focus.log)" = 2
test "$(grep -c 'MA4278 lifetime' ma4278/raw/race.log)" = 2
test "$(grep -c 'MA4254 replay' ma4278/raw/race.log)" = 44
for i in 1 2 3;do
 case $i in 2) arms=(carry stock);; *) arms=(stock carry);; esac
 for a in "${arms[@]}";do
  case $a in stock) exe=ma4254/tmp/stock.test;; carry)exe=ma4278/tmp/carry.test;; esac
  run_phase "r$i-$a" "ma4278/raw/r$i-$a.log" "$exe" -test.short -test.v -test.run '^TestMA4254Replay$' -test.count 1 -test.timeout 480s
  test "$(grep -c 'MA4254 replay' "ma4278/raw/r$i-$a.log")" = 44
  test "$(grep -c 'MA4254 retain' "ma4278/raw/r$i-$a.log")" = 12
 done
done
cd ma4278/src
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3984/upstream/zeros3.go
forward=../candidate-signed-range-bounded-zn7-carry.patch
reverse=../reverse-signed-range-bounded-zn7-carry.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
git hash-object zeros3.go >../raw/engine.blob
printf '0\n' >../run.exit
