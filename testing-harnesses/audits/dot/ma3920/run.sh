#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
if [[ ! -f ma3782/run.exit ]];then bash ma3782/run.sh;fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3782/upstream/zeros3.go)" = e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47
test "$(cat ma3782/run.exit)" = 0
test ! -f ma3920/run.exit || exit 0
for arm in ma3894 ma3910;do test "$(cat "$arm/run.exit")" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3920/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3782/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3920/src/;done
python3 ma3920/compose.py ma3782/upstream/zeros3.go ma3920/tmp/unstamped.go
python3 ma3894/prepare.py ma3872/ma3872_test.go ma3920/src/audit_recon_rank_test.go ma3782/upstream/zeros3.go
python3 ma3910/prepare.py ma3892/ma3892_test.go ma3920/src/audit_recon_windows_test.go ma3782/upstream/zeros3.go
cd ma3920/src
rm -f audit_recon_price_test.go # generated portable overlay used only for the missing gate
gofmt -w ../tmp/unstamped.go audit_recon_*_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp ../tmp/unstamped.go zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3782/owner-root.json zeros3.go audit_recon_*_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
race_targets='^Test(MA3894(ExactWideRank|RealPlan)|MA3910WindowPricing|B5ReconRelayout)$'
targets='^Test(MA3894(ExactWideRank|RealPlan)|MA3910WindowPricing|B5ReconRelayout|DF45ProducerIdentity)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA3920_RACE=1 bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=460s
for p in focus race;do
 test "$(grep -c 'MA3894 exact' "../raw/$p.log")" = 5
done
# The original *_windows_test.go is GOOS-specific. Preserve the normal
# rank/relayout/producer and race receipts, then run the missing estimator
# from a portable generated name without repeating those native checks.
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 4
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 3
cp audit_recon_windows_test.go audit_recon_price_test.go
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;portable=$(sha256sum audit_recon_price_test.go)"
run_phase window-focus ../raw/window-focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run '^TestMA3910WindowPricing$' -count=1 -timeout=380s
run_phase window-race ../raw/window-race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run '^TestMA3910WindowPricing$' -count=1 -timeout=460s
for p in window-focus window-race;do
 test "$(grep -c 'MA3910 exact' "../raw/$p.log")" = 1
 test "$(grep -c '^--- PASS: TestMA3910WindowPricing' "../raw/$p.log")" = 1
done

for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3782/upstream/zeros3.go
forward=../candidate-recon-planner-bundle.patch
reverse=../reverse-recon-planner-bundle.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
printf '0\n' >../run.exit
