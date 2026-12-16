#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma3984/run.exit)" = 0
test "$(cat ma4106/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(cat ma3984/run.exit)" = 0
test ! -f ma4172/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4172/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4172/src/;done
test "$(cat ma4156/run.exit)" = 0
python3 ma4156/instrument.py ma3984/upstream/zeros3.go ma4172/tmp/instrument.go
python3 ma4172/generate.py ma4172/tmp/instrument.go ma4172/src/zeros3.go
python3 ma4106/probe.py ma4076/ma4076_test.go ma4172/tmp/derived.go
python3 ma4136/probe.py ma4172/tmp/derived.go ma4172/tmp/trace.go
python3 ma4156/probe.py ma4172/tmp/trace.go ma4172/tmp/cold.go
gofmt -w ma4172/tmp/cold.go
python3 ma4172/probe.py ma4172/tmp/cold.go ma4172/src/audit_history_prune_typed_test.go
python3 ma4106/acquire.py >&2
export ZEROS3_MA4106_DIR="$PWD/ma4106"
mkdir -p ma4172/tmp/stores
export ZEROS3_AUDIT_EXT4_TMP="$PWD/ma4172/tmp/stores"
cd ma4172/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json ../../ma4106/manifest.json zeros3.go audit_history_prune_typed_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^(TestMA4172Cold)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA4106_RACE=1 bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4172 exact' "../raw/$p.log")" = 3;done
printf '0\n' >../run.exit
