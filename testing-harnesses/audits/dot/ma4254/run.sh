#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4238/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4254/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
audit="$PWD"
mkdir -p ma4254/{stock,carry,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
export ZEROS3_MA4254_DIR="$PWD/ma4196"
python3 ma4254/fixture.py ma4238/src/audit_history_prune_typed_test.go "$tmp/fixture.go"
for arm in stock carry;do
 for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "ma4254/$arm/";done
 cp "$tmp/fixture.go" "ma4254/$arm/zeros3_ma4254_fixture_test.go"
 cp ma4254/bench_test.go "ma4254/$arm/zeros3_ma4254_bench_test.go"
done
cp ma3984/upstream/zeros3.go ma4254/stock/zeros3.go
python3 ma4254/generate.py ma3984/upstream/zeros3.go "$tmp/unstamped.go"
gofmt -w "$tmp/unstamped.go" ma4254/{stock,carry}/zeros3_ma4254_*_test.go
( cd ma4254/carry; . ../../run-tools/stamp-df108-clean.sh; audit_df108_stamp "$tmp/unstamped.go" zeros3.go )
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3984/owner-root.json ma4254/{stock,carry}/zeros3.go ma4254/stock/zeros3_ma4254_*_test.go ma4196/manifest.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" run-tools/go-fixture-test.sh | cut -d' ' -f1)"
for arm in stock carry;do
 (cd "ma4254/$arm"; run_executable_phase "native-$arm" "../raw/native-$arm.log" "../tmp/$arm.test" bash ../../run-tools/go-fixture-test.sh -c -o "../tmp/$arm.test")
done
test -x ma4254/tmp/stock.test
test -x ma4254/tmp/carry.test
( cd ma4254/carry; run_phase producer ../raw/producer.log ../tmp/carry.test -test.short -test.v -test.run '^TestDF45ProducerIdentity$' -test.count 1 -test.timeout 60s )
test "$(grep -c '^--- PASS: TestDF45ProducerIdentity' ma4254/raw/producer.log)" = 1
if [[ ! -f ma4254/tmp/current-store ]];then
    new=
    if [[ -f ma4254/raw/freeze.log.freeze.sha256 ]];then
        for q in "$PWD"/ma4254/tmp/frozen.*;do
            if [[ -s "$q/pythia.record.sha256" && -s "$q/olmo.record.sha256" ]] &&
                grep -Fq "MA4254 frozen pythia record=$(cat "$q/pythia.record.sha256")" ma4254/raw/freeze.log &&
                grep -Fq "MA4254 frozen olmo record=$(cat "$q/olmo.record.sha256")" ma4254/raw/freeze.log;then
                new="$q"
                break
            fi
        done
    fi
    if [[ -z "$new" ]];then
        new="$(mktemp -d "$PWD/ma4254/tmp/frozen.XXXXXX")"
        ZEROS3_MA4254_STORES="$new" AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;frozen=${new##*/}" run_phase freeze ma4254/raw/freeze.log ma4254/tmp/stock.test -test.short -test.v -test.run '^TestMA4254Freeze$' -test.count 1 -test.timeout 420s
    fi
    test "$(grep -c 'MA4254 frozen' ma4254/raw/freeze.log)" = 2
    test -s "$new/pythia.record.sha256"
    test -s "$new/olmo.record.sha256"
    printf '%s\n' "$new" >ma4254/tmp/current-store.verified
    mv -T ma4254/tmp/current-store.verified ma4254/tmp/current-store
fi
export ZEROS3_MA4254_STORES="$(cat ma4254/tmp/current-store)"
[[ "$ZEROS3_MA4254_STORES" == "$audit/ma4254/tmp/frozen."* ]]
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$ZEROS3_MA4254_STORES"/*.record.sha256 | cut -d' ' -f1);$(sha256sum ma4254/tmp/{stock,carry}.test|cut -d' ' -f1)"
for round in 1 2 3;do
 if (( round%2 ));then arms=(stock carry);else arms=(carry stock);fi
 for arm in "${arms[@]}";do
  run_phase "r$round-$arm" "ma4254/raw/r$round-$arm.log" "ma4254/tmp/$arm.test" -test.short -test.v -test.run '^TestMA4254Replay$' -test.count 1 -test.timeout 480s
  test "$(grep -c 'MA4254 replay' "ma4254/raw/r$round-$arm.log")" = 44
  test "$(grep -c 'MA4254 retain' "ma4254/raw/r$round-$arm.log")" = 12
 done
done
( cd ma4254/carry; run_executable_phase native-race ../raw/native-race.log ../tmp/carry-race.test bash ../../run-tools/go-fixture-test.sh -race -c -o ../tmp/carry-race.test )
run_phase race ma4254/raw/race.log ma4254/tmp/carry-race.test -test.short -test.v -test.run '^TestMA4254Replay$' -test.count 1 -test.timeout 480s
test "$(grep -c 'MA4254 replay' ma4254/raw/race.log)" = 44
( cd ma4254/carry;
  for arch in amd64 arm64;do run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go;done
  src=../../ma3984/upstream/zeros3.go
  forward=../candidate-verified-zn7-boundary-carry.patch
  reverse=../reverse-verified-zn7-boundary-carry.patch
  rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
  rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
  patch --batch -o "$tmp/forward" "$src" "$forward" >&2
  cmp "$tmp/forward" zeros3.go
  patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
  cmp "$tmp/inverse" "$src"
  sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
  git hash-object zeros3.go >../raw/engine.blob
)
printf '0\n' >ma4254/run.exit
