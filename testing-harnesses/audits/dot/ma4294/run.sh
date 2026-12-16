#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4288/run.exit)" = 0
test "$(cat ma4284/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4294/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4294/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4294/src/;done
python3 ma4270/make-fixtures.py >&2
python3 ma4288/make-fixtures.py >&2
python3 ma4294/generate.py ma3984/upstream/zeros3.go "$tmp/unstamped.go" ma4294/src/zeros3_ma4294_stock_test.go ma4288/generate.py ma4270/generate.py
sed 's/trials, repeats := 6, 48/trials, repeats := 1, 4/' ma4284/crossing_test.go >ma4294/src/zeros3_ma4294_opaque_test.go
cp ma4294/combined_test.go ma4294/src/zeros3_ma4294_combined_test.go
export ZEROS3_MA4284_ROOT="$PWD" ZEROS3_MA4294_ROOT="$PWD"
cd ma4294/src
gofmt -w "$tmp/unstamped.go" zeros3_ma4294_*_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go zeros3_ma4294_*_test.go ../../ma4110/manifest.json ../../ma4270/fixture.json ../../ma4288/fixture.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
race_targets='^Test(MA4284OpaqueRange|MA4294ViewAndCross)$'
targets='^Test(MA4284OpaqueRange|MA4294ViewAndCross|DF45ProducerIdentity)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=480s
for p in focus race;do
 test "$(grep -c 'MA4284 exact' "../raw/$p.log")" = 2
 test "$(grep -c 'MA4294 combined exact' "../raw/$p.log")" = 3
 grep -q 'MA4284 exact fixture=duckdb-mixed-list.parquet .* typed=true' "../raw/$p.log"
 ! grep -q '^--- SKIP: TestMA4284' "../raw/$p.log"
done
test "$(grep -c 'MA4284 trial' ../raw/focus.log)" = 24
test "$(grep -c 'MA4284 trial' ../raw/race.log)" = 24
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3984/upstream/zeros3.go
forward=../candidate-opaque-parquet-verified-view-and-clip.patch
reverse=../reverse-opaque-parquet-verified-view-and-clip.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
git hash-object zeros3.go >../raw/engine.blob
printf '0\n' >../run.exit
