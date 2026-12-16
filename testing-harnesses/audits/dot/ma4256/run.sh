#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4244/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma4244/src/zeros3.go)" = "$(cat ma4244/raw/engine.blob)"
test ! -f ma4256/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4256/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4256/src/;done
for f in zeros3.go zeros3_ma4244_{stock,serialized}_test.go;do cp "ma4244/src/$f" "ma4256/src/$f";done
python3 ma4256/probe.py ma4244/src/audit_history_prune_typed_test.go ma4256/src/audit_history_prune_typed_test.go
python3 ma4204/make-fixtures.py >&2
export ZEROS3_MA4244_DIR="$PWD/ma4204" ZEROS3_AUDIT_EXT4_TMP="$PWD/ma4256/tmp/stores"
cd ma4256/src
gofmt -w audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4244_*_test.go ../../ma4204/manifest.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run '^TestMA4256ParserReplay$' -count=1 -timeout=380s
test "$(grep -c 'MA4256 parser' ../raw/focus.log)" = 32
test "$(grep -c 'MA4256 exact' ../raw/focus.log)" = 2
printf '0\n' >../run.exit
