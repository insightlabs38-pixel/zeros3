#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma3984/run.exit)" = 0
test "$(cat lr964/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(cat ma3984/run.exit)" = 0
test ! -f ma4026/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4026/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4026/src/;done
cp ma3984/upstream/zeros3.go ma4026/src/zeros3.go
cp ma4026/ma4026_test.go ma4026/src/audit_history_prune_typed_test.go
python3 lr964/acquire.py >&2
export ZEROS3_LR964_DIR="$PWD/lr964"
cd ma4026/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json ../../lr964/manifest.json zeros3.go audit_history_prune_typed_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^(TestMA4026ActiveModelBaseline)$'
mode=0
prior=../prior-cdc-attempt.log
if [[ -f "$prior" ]] && grep -qx "source=f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e" ../prior-cdc-receipt.txt &&
 grep -qx "aggregate_sha256=$(sha256sum "$prior" | cut -d' ' -f1)" ../prior-cdc-receipt.txt;then
 for family in qwen smol olmo;do
  test "$(grep -c "MA4026 baseline family=$family mode=cdc " "$prior")" = 1
  test "$(grep -c -- "--- PASS: TestMA4026ActiveModelBaseline/$family/cdc " "$prior")" = 1
 done
 mode=1
fi
run_phase focus ../raw/focus.log env MA4026_MODELS_ONLY="$mode" bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env LR964_RACE=1 bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4026 exact' "../raw/$p.log")" = 3;done
printf '0\n' >../run.exit
