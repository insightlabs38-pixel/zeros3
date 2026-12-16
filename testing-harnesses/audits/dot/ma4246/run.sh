#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4230/run.exit)" = 0
test "$(cat lr1024/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4246/run.exit || exit 0
sha256sum -c lr1024/inputs.sha256 >&2
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4246/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4246/src/;done
test "$(cat ma4222/run.exit)" = 0
python3 ma4204/make-fixtures.py >&2
export ZEROS3_MA4246_DIR="$PWD/ma4204" ZEROS3_AUDIT_EXT4_TMP="$PWD/ma4246/tmp/stores" ZEROS3_MA4246_ARROW="$PWD/lr1024/observations.jsonl"
python3 ma4118/helpers.py ma4090/ma4090_test.go ma4246/src/zeros3_ma4246_footprint_test.go
cp ma4222/src/zeros3.go ma4246/src/zeros3.go
python3 ma4230/probe.py ma4222/src/audit_history_prune_typed_test.go "$tmp/base.go"
gofmt -w "$tmp/base.go"
python3 ma4246/derive.py "$tmp/base.go" ma4246/src/audit_history_prune_typed_test.go
cp ma4246/client_test.go ma4246/src/zeros3_ma4246_client_test.go
cd ma4246/src
gofmt -w zeros3.go audit_history_prune_typed_test.go zeros3_ma4246_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4246_*_test.go ../../ma4204/manifest.json ../../lr1024/observations.jsonl);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
targets='^TestMA4246ParquetFooterComponents$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4246 exact' "../raw/$p.log")" = 2;test "$(grep -c 'MA4246 pair' "../raw/$p.log")" = 16;done
printf '0\n' >../run.exit
