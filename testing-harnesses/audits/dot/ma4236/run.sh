#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4220/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma4236/run.exit || exit 0
test "$(git hash-object ma4198/src/zeros3.go)" = "$(cat ma4198/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4236/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4236/src/;done
python3 ma4236/generate.py ma4198/src/zeros3.go "$tmp/experiment.go"
python3 ma4236/probe.py "$tmp/experiment.go" ma4198/src/zeros3_ma4198_stock_test.go ma4220/src/audit_history_prune_typed_test.go ma4236/src/{zeros3.go,zeros3_ma4236_stock_test.go,audit_history_prune_typed_test.go}
sed 's/ma4220SetCache/ma4236SetCache/g' ma4220/cache_test.go >ma4236/src/zeros3_ma4236_cache_test.go
export ZEROS3_MA4236_EXT4="$PWD/ma4236/tmp/stores"
cd ma4236/src
gofmt -w zeros3.go zeros3_ma4236_*_test.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4236_*_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
target='^TestMA4236FullPackSampler$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$target" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$target" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4236 exact' "../raw/$p.log")" = 11;done
test "$(grep -c 'MA4236 trial' ../raw/focus.log)" = 1188
test "$(grep -c 'MA4236 trial' ../raw/race.log)" = 396
printf '0\n' >../run.exit
