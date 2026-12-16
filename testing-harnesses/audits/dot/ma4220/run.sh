#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4198/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4220/run.exit || exit 0
test "$(git hash-object ma4198/src/zeros3.go)" = "$(cat ma4198/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4220/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4220/src/;done
cp "$PWD/ma4198/src/zeros3.go" ma4220/src/zeros3.go.verified
test "$(git hash-object ma4220/src/zeros3.go.verified)" = "$(cat ma4198/raw/engine.blob)"
mv -f ma4220/src/zeros3.go.verified ma4220/src/zeros3.go
ln -sfn "$PWD/ma4198/src/zeros3_ma4198_stock_test.go" ma4220/src/zeros3_ma4198_stock_test.go
cp ma4220/cache_test.go ma4220/src/zeros3_ma4220_cache_test.go
python3 ma4220/probe.py ma4198/src/audit_history_prune_typed_test.go ma4220/src/audit_history_prune_typed_test.go
export ZEROS3_MA4220_EXT4="$PWD/ma4220/tmp/stores"
cd ma4220/src
gofmt -w audit_history_prune_typed_test.go zeros3_ma4220_cache_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4198_stock_test.go zeros3_ma4220_cache_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
target='^TestMA4220FullPackSampler$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$target" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$target" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4220 exact' "../raw/$p.log")" = 8;done
test "$(grep -c 'MA4220 trial' ../raw/focus.log)" = 384
test "$(grep -c 'MA4220 trial' ../raw/race.log)" = 128
printf '0\n' >../run.exit
