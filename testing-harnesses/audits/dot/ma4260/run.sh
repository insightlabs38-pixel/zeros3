#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4252/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4260/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4260/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4260/src/;done
sha256sum -c ma4252/input-engine.sha256 >&2
python3 ma4260/generate.py ma3984/upstream/zeros3.go ma4252/src/zeros3.go "$tmp/unstamped.go"
cp ma4260/holdout_test.go ma4260/src/zeros3_ma4260_holdout_test.go
sed 's/ma4220SetCache/ma4260SetCache/g' ma4220/cache_test.go >ma4260/src/zeros3_ma4260_cache_test.go
mkdir -p ma4260/tmp/stores
export ZEROS3_MA4260_EXT4="$PWD/ma4260/tmp/stores" ZEROS3_MA4260_SOURCE="$PWD/ma4260/tmp/go.payload" ZEROS3_MA4260_PARQUET="$PWD/ma4260/tmp/parquet.payload"
expected="$(python3 -c 'import json; print(next(x["sha256"] for x in json.load(open("ma4110/manifest.json")) if x["file"]=="pa_brotli.parquet"))')"
test "$(sha256sum ma4110/data/pa_brotli.parquet|cut -d' ' -f1)" = "$expected"
cp ma3984/upstream/zeros3.go "$ZEROS3_MA4260_SOURCE"
cp ma4110/data/pa_brotli.parquet "$ZEROS3_MA4260_PARQUET"
sha256sum "$ZEROS3_MA4260_SOURCE"|cut -d' ' -f1 >"$ZEROS3_MA4260_SOURCE.ma4260-sha256"
printf '%s
' "$expected" >"$ZEROS3_MA4260_PARQUET.ma4260-sha256"
cd ma4260/src
gofmt -w "$tmp/unstamped.go" zeros3_ma4260_*_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go zeros3_ma4260_*_test.go ../../ma4110/manifest.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
race_targets='^Test(MA4260ReadOnlyHoldout|DF72(DefaultPassCompressesRawPacks|RepackRawMinBenefit))$'
targets='^Test(MA4260ReadOnlyHoldout|DF72(DefaultPassCompressesRawPacks|RepackRawMinBenefit)|DF45ProducerIdentity)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=420s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=520s
for p in focus race;do
 test "$(grep -c 'MA4260 exact' "../raw/$p.log")" = 20
 ! grep -q '^--- SKIP: TestMA4260' "../raw/$p.log"
done
test "$(grep -c 'MA4260 trial' ../raw/focus.log)" = 640
test "$(grep -c 'MA4260 trial' ../raw/race.log)" = 320
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3984/upstream/zeros3.go
forward=../candidate-sealed-mask-sampler.patch
reverse=../reverse-sealed-mask-sampler.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
git hash-object zeros3.go >../raw/engine.blob
printf '0\n' >../run.exit
