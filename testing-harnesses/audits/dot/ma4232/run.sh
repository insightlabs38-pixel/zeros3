#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4216/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma4216/src/zeros3.go)" = "$(cat ma4216/raw/engine.blob)"
test ! -f ma4232/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4232/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4232/src/;done
for f in zeros3.go audit_history_prune_typed_test.go zeros3_ma4216_{stock,footprint}_test.go;do cp "ma4216/src/$f" "ma4232/src/$f";done
export ZEROS3_MA4216_DIR="$PWD/ma4204" ZEROS3_AUDIT_EXT4_TMP="$PWD/ma4232/tmp/stores"
cd ma4232/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_history_prune_typed_test.go zeros3_ma4216_*_test.go ../../ma4204/manifest.json);$GOMAXPROCS;profile=v1 objects/bytes rate1;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
marker=../raw/profile.log.focus.sha256
profile=../tmp/parquet-allocation.pprof
proof=../raw/profile.sha256
if [[ -f "$marker" ]] && ! { [[ -s "$proof" && -f "$profile" ]] && sha256sum -c "$proof" >/dev/null; };then
    cp "$marker" "$marker.no-matching-profile"
    rm -- "$marker"
fi
run_phase focus ../raw/profile.log bash ../../run-tools/go-fixture-test.sh -short -v -run '^TestMA4216ParquetFooterComponents$' -count=1 -timeout=380s -memprofilerate=1 -o ../tmp/profile.test -memprofile "$profile"
test "$(grep -c 'MA4216 exact' ../raw/profile.log)" = 2
test -s "$profile"
sha256sum "$profile" >"$proof"
for sample in alloc_objects alloc_space;do
    for scope in direct serialized;do
        case "$scope" in
        direct) fn='repSCparquetParsedRecipe';;
        serialized) fn='ma4216StockRecipe';;
        esac
        go tool pprof -top "-$sample" -nodecount=40 -focus="$fn" "$profile" >"../raw/$scope-$sample.log" 2>&1
    done
done
printf '0\n' >../run.exit
