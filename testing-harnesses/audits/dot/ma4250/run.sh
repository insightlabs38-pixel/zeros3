#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4234/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4250/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4250/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4250/src/;done
cp ma4224/src/zeros3.go ma4250/src/zeros3.go
python3 ma4234/probe.py ma4224/src/audit_history_prune_typed_test.go "$tmp/seed.go"
gofmt -w "$tmp/seed.go"
python3 ma4250/probe.py "$tmp/seed.go" ma4250/src/audit_history_prune_typed_test.go
cp ma4250/cache_test.go ma4250/src/zeros3_ma4250_cache_test.go
cp ma4196/shadow_test.go ma4250/src/zeros3_ma4250_shadow_test.go
cp ma4208/control_test.go ma4250/src/zeros3_ma4250_control_test.go
sed -e "s/MA4218 frontier/MA4250 frontier/" ma4218/trace_test.go >ma4250/src/zeros3_ma4250_trace_test.go
export ZEROS3_MA4250_DIR="$PWD/ma4196" ZEROS3_AUDIT_EXT4_TMP="$PWD/ma4250/tmp/stores"
cd ma4250/src
gofmt -w zeros3.go audit_history_prune_typed_test.go zeros3_ma4250_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json ../../ma4196/manifest.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4250_*_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^TestMA4250Cold$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA4106_RACE=1 bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do
  test "$(grep -c 'MA4250 exact' "../raw/$p.log")" = 2
  test "$(grep -c '^--- PASS: TestMA4250Cold' "../raw/$p.log")" = 1
done
test "$(grep -c 'MA4250 sweep' ../raw/focus.log)" = 224
test "$(grep -c 'MA4250 sweep' ../raw/race.log)" = 96
printf '0\n' >../run.exit
