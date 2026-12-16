#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma3984/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(cat ma3984/run.exit)" = 0
test ! -f ma4204/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4204/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4204/src/;done
test "$(cat ma4202/run.exit)" = 0
export ZEROS3_MA4204_DIR="$PWD/ma4204"
python3 ma4204/make-fixtures.py >&2
mkdir -p ma4204/tmp/stores
export ZEROS3_AUDIT_EXT4_TMP="$PWD/ma4204/tmp/stores"
python3 ma4118/helpers.py ma4090/ma4090_test.go ma4204/src/zeros3_ma4204_footprint_test.go
python3 ma4176/generate.py ma3984/upstream/zeros3.go ma4204/tmp/inline.go
python3 ma4188/generate.py ma4204/tmp/inline.go ma4204/tmp/external.go
python3 ma4202/generate.py ma4204/tmp/external.go ma4204/tmp/aligned.go
python3 ma4204/generate.py ma4204/tmp/aligned.go ma4204/src/zeros3.go
python3 ma4188/probe.py ma4176/ma4176_test.go ma4204/tmp/external-test.go
gofmt -w ma4204/tmp/external-test.go
python3 ma4202/probe.py ma4204/tmp/external-test.go ma4204/tmp/aligned-test.go
gofmt -w ma4204/tmp/aligned-test.go
python3 ma4204/probe.py ma4204/tmp/aligned-test.go ma4204/src/audit_history_prune_typed_test.go
cd ma4204/src
gofmt -w zeros3.go audit_history_prune_typed_test.go zeros3_ma4204_footprint_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4204_footprint_test.go ../manifest.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^TestMA4204ParquetFooterComponents$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4204 exact' "../raw/$p.log")" = 2;done
printf '0\n' >../run.exit
