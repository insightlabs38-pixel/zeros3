#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
if [[ ! -f ma3984/run.exit ]];then bash ma3984/run.sh;fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(cat ma3984/run.exit)" = 0
test ! -f ma4210/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4210/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4210/src/;done
python3 ma4210/generate.py ma3984/upstream/zeros3.go ma4210/tmp/unstamped.go ma4210/src/zeros3_ma4210_stock_test.go
cp ma4210/seek_test.go ma4210/src/audit_history_prune_typed_test.go
cd ma4210/src
gofmt -w ../tmp/unstamped.go audit_history_prune_typed_test.go zeros3_ma4210_stock_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp ../tmp/unstamped.go zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go audit_history_prune_typed_test.go zeros3_ma4210_stock_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d" " -f1)"
targets='^(TestMA4210(Seek|Gaps)|TestDF110ZN7GlobalOption|TestDF45ProducerIdentity|TestAuthorityZN7(QuantizedDerivationKeepsSourceAndImatrixAlive|BaseRetentionRevertAndFeature)|TestZN7EncoderStoresNonportableWindowsAsBytes)$'
race_targets='^(TestMA4210(Seek|Gaps)|TestDF110ZN7GlobalOption|TestAuthorityZN7(QuantizedDerivationKeepsSourceAndImatrixAlive|BaseRetentionRevertAndFeature)|TestZN7EncoderStoresNonportableWindowsAsBytes)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA4210 exact' "../raw/$p.log")" = 7;done
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 7
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 6
run_phase bench ../raw/bench.log bash ../../run-tools/go-fixture-test.sh -run '^$' -bench '^BenchmarkMA4210Window$' -benchtime=100ms -count=6 -timeout=180s

for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3984/upstream/zeros3.go
forward=../candidate-bounded-zn7-window-seek.patch
reverse=../reverse-bounded-zn7-window-seek.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
printf '0\n' >../run.exit
