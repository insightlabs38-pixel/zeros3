#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4266/run.exit)" = 0
test "$(cat ma4294/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
for s in ma4266 ma4294;do test "$(git hash-object "$s/src/zeros3.go")" = "$(cat "$s/raw/engine.blob")";done
test ! -f ma4304/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4304/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4304/src/;done
python3 ma4304/generate.py ma3984/upstream/zeros3.go ma4266/src/zeros3.go ma4294/src/zeros3.go "$tmp/unstamped.go"
cp ma4266/src/{audit_history_prune_typed_test.go,zeros3_ma4266_*_test.go} ma4304/src/
cp ma4294/src/zeros3_ma4294_*_test.go ma4304/src/
cp ma4304/mixed_test.go ma4304/src/zeros3_ma4304_mixed_test.go
for s in ma4204 ma4270 ma4288 ma4304;do python3 "$s/make-fixtures.py" >&2;done
export ZEROS3_MA4266_DIR="$PWD/ma4204" ZEROS3_MA4266_HOLD="$PWD/ma4110" ZEROS3_AUDIT_EXT4_TMP="$PWD/ma4304/tmp/stores"
export ZEROS3_MA4284_ROOT="$PWD" ZEROS3_MA4294_ROOT="$PWD" ZEROS3_MA4304_ROOT="$PWD/ma4304"
cd ma4304/src
gofmt -w "$tmp/unstamped.go" audit_history_prune_typed_test.go zeros3_ma4266_*_test.go zeros3_ma4294_*_test.go zeros3_ma4304_mixed_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4266_*_test.go zeros3_ma4294_*_test.go zeros3_ma4304_mixed_test.go ../../ma4204/manifest.json ../../ma4110/manifest.json ../../ma4270/fixture.json ../../ma4288/fixture.json ../fixture.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
targets='^Test(MA4266(ParquetFooterComponents|ExplicitBoundaries|IndependentParquet)|MA4284OpaqueRange|MA4294ViewAndCross|MA4304MixedTypedAndOpaque|DF45ProducerIdentity)$'
race_targets='^Test(MA4266(ParquetFooterComponents|ExplicitBoundaries|IndependentParquet)|MA4284OpaqueRange|MA4294ViewAndCross|MA4304MixedTypedAndOpaque)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=440s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=560s
for p in focus race;do
 test "$(grep -c 'MA4266 scoped' "../raw/$p.log")" = 6
 test "$(grep -c 'MA4284 exact' "../raw/$p.log")" = 2
 test "$(grep -c 'MA4294 combined exact' "../raw/$p.log")" = 3
 test "$(grep -c 'MA4304 mixed exact' "../raw/$p.log")" = 1
done
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3984/upstream/zeros3.go
forward=../candidate-scoped-parquet-and-verified-opaque.patch
reverse=../reverse-scoped-parquet-and-verified-opaque.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
git hash-object zeros3.go >../raw/engine.blob
printf '0\n' >../run.exit
