#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma3984/run.exit)" = 0
test "$(cat ma4090/run.exit)" = 0
test "$(cat ma4106/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(cat ma3984/run.exit)" = 0
test ! -f ma4206/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4206/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4206/src/;done
test "$(cat ma4192/run.exit)" = 0
test "$(cat ma4148/run.exit)" = 0
python3 ma4148/generate.py ma3984/upstream/zeros3.go ma4206/tmp/depth.go
python3 ma4166/generate.py ma4206/tmp/depth.go ma4206/src/zeros3.go
python3 ma4148/probe.py ma4118/ma4118_test.go ma4206/tmp/typed.go
gofmt -w ma4206/tmp/typed.go
python3 ma4166/probe.py ma4206/tmp/typed.go ma4206/tmp/flatten.go
gofmt -w ma4206/tmp/flatten.go
python3 ma4192/probe.py ma4206/tmp/flatten.go ma4206/tmp/sibling.go
gofmt -w ma4206/tmp/sibling.go
python3 ma4206/probe.py ma4206/tmp/sibling.go ma4206/src/audit_history_prune_typed_test.go
python3 ma4106/acquire.py >&2
test "$(cat ma4118/run.exit)" = 0
python3 ma4118/acquire.py >&2
export ZEROS3_MA4106_DIR="$PWD/ma4106" ZEROS3_MA4118_DIR="$PWD/ma4118"
python3 ma4118/helpers.py ma4090/ma4090_test.go ma4206/src/zeros3_ma4206_helpers_test.go
mkdir -p ma4206/tmp/stores
export ZEROS3_AUDIT_EXT4_TMP="$PWD/ma4206/tmp/stores"
cd ma4206/src
gofmt -w zeros3.go audit_history_prune_typed_test.go zeros3_ma4206_helpers_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json ../../ma4106/manifest.json ../../ma4118/manifest.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4206_helpers_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^(TestMA4206FlattenWithLiveSibling)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env LR970_RACE=1 bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4206 exact' "../raw/$p.log")" = 3;done
printf '0\n' >../run.exit
