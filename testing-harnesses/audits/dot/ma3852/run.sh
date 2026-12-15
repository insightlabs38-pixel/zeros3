#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
if [[ ! -f ma3782/run.exit ]];then bash ma3782/run.sh;fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3782/upstream/zeros3.go)" = e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47
test "$(cat ma3782/run.exit)" = 0
test ! -f ma3852/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3852/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3782/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3852/src/;done
python3 ma3852/generate.py ma3782/upstream/zeros3.go ma3852/tmp/unstamped.go
test "$(cat ma3788/run.exit)" = 0
test "$(cat ma3792/run.exit)" = 0
test "$(cat ma3822/run.exit)" = 0
python3 lr934/hydrate.py >&2
cp ma3788/ma3788_test.go ma3852/src/audit_root_replacement_test.go
cp ma3792/ma3792_test.go ma3852/src/audit_zip_memory_test.go
cp ma3852/ma3852_test.go ma3852/src/audit_shared_cache_test.go
python3 ma3822/prepare-test.py ma3794/ma3794_test.go ma3852/src/audit_history_prune_typed_test.go
cd ma3852/src
gofmt -w ../tmp/unstamped.go audit_history_prune_typed_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp ../tmp/unstamped.go zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3782/owner-root.json zeros3.go audit_*_test.go ../../lr934/fixtures/pydantic-core.whl ../../lr934/fixtures/sqlglot.whl);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
p='TestMA3788(QuietAndPressure|Signed|Concurrent|Contract|OtherKindPrefix)|TestMA3792(StoredWhole|WriteFailure|PressureWheels|Signed)|TestDF107Zip(SeekIntegrity|ConcurrentFirstTouch)|TestMA3822ExePublishMemory|TestMA3852MixedCache'
targets="^($p|TestDF109ExeLifecycle|TestDF45ProducerIdentity)$"
race_targets="^($p)$"
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA3792_RACE=1 bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA3852 exact' "../raw/$p.log")" = 1;done
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 15
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 13
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3782/upstream/zeros3.go
forward=../candidate-composed-bounded-memory.patch
reverse=../reverse-composed-bounded-memory.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
printf '0\n' >../run.exit
