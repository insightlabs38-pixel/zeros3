#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
if [[ ! -f ma3984/run.exit ]];then bash ma3984/run.sh;fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(cat ma3984/run.exit)" = 0
test ! -f ma4194/run.exit || exit 0
test "$(cat ma4144/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4194/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4194/src/;done
test "$(cat ma4178/run.exit)" = 0
python3 ma4144/make-fixtures.py
export MA4144_ROOT="$PWD/ma4144"
python3 ma4160/generate.py ma3984/upstream/zeros3.go ma4194/tmp/bounded.go
python3 ma4178/generate.py ma4194/tmp/bounded.go ma4194/tmp/sparse.go
python3 ma4194/generate.py ma4194/tmp/sparse.go ma4194/tmp/unstamped.go
python3 ma4194/probe.py ma4178/ma4178_test.go ma4194/src/audit_history_prune_typed_test.go
sed 's/MA4160/MA4194/g' ma4160/restart_test.go >ma4194/src/zeros3_ma4194_restart_test.go
cd ma4194/src
gofmt -w ../tmp/unstamped.go audit_history_prune_typed_test.go zeros3_ma4194_restart_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp ../tmp/unstamped.go zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4194_restart_test.go ../../ma4144/fixture.json ../../ma4110/manifest.json);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^Test(MA4194CompleteFrameReserve|MA4194ForcedFallback|MA4194RestartBoundaries|DF45ProducerIdentity)$'
race_targets='^Test(MA4194CompleteFrameReserve|MA4194ForcedFallback|MA4194RestartBoundaries)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4194 exact' "../raw/$p.log")" = 11;done
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 4
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 3

for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3984/upstream/zeros3.go
forward=../candidate-bounded-zstd-short-heads.patch
reverse=../reverse-bounded-zstd-short-heads.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
printf '0\n' >../run.exit
