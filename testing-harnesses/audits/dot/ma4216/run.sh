#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
if [[ ! -f ma3984/run.exit ]];then bash ma3984/run.sh;fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(cat ma3984/run.exit)" = 0
test ! -f ma4216/run.exit || exit 0
test "$(cat ma4204/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4216/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4216/src/;done
python3 ma4216/generate.py ma3984/upstream/zeros3.go ma4216/tmp/unstamped.go ma4216/src/zeros3_ma4216_stock_test.go
python3 ma4216/probe.py ma4204/src/audit_history_prune_typed_test.go ma4216/src/audit_history_prune_typed_test.go
python3 ma4118/helpers.py ma4090/ma4090_test.go ma4216/src/zeros3_ma4216_footprint_test.go
export ZEROS3_MA4216_DIR="$PWD/ma4204" ZEROS3_AUDIT_EXT4_TMP="$PWD/ma4216/tmp/stores"
mkdir -p "$ZEROS3_AUDIT_EXT4_TMP"
cd ma4216/src
gofmt -w ../tmp/unstamped.go audit_history_prune_typed_test.go zeros3_ma4216_*_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp ../tmp/unstamped.go zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4216_*_test.go ../../ma4204/manifest.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^(TestMA4216ParquetFooterComponents|TestDF45ProducerIdentity)$'
focus_passes=2
if [[ -f ../retained-producer.sha256 && -f ../initial-fixture.log ]];then
    read -r expected_engine expected_log <../retained-producer.sha256
    if [[ "$(git hash-object zeros3.go)" == "$expected_engine" &&
          "$(sha256sum ../initial-fixture.log|cut -d' ' -f1)" == "$expected_log" ]] &&
       grep -q '^--- PASS: TestDF45ProducerIdentity ' ../initial-fixture.log;then
        targets='^TestMA4216ParquetFooterComponents$'
        focus_passes=1
    fi
fi
race_targets='^TestMA4216ParquetFooterComponents$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=460s
for p in focus race;do
    test "$(grep -c 'MA4216 exact' "../raw/$p.log")" = 2
    test "$(grep -c 'MA4216 parse allocs' "../raw/$p.log")" = 2
done
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = "$focus_passes"
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 1

for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3984/upstream/zeros3.go
forward=../candidate-split-parquet-recipe-input.patch
reverse=../reverse-split-parquet-recipe-input.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
printf '0\n' >../run.exit
