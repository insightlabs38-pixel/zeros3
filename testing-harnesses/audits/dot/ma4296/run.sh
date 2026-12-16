#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4286/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4296/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4296/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
export ZEROS3_MA4254_DIR="$PWD/ma4196" ZEROS3_MA4254_STORES="$(cat ma4254/tmp/current-store)"
test -s "$ZEROS3_MA4254_STORES/pythia.record.sha256"
test -s "$ZEROS3_MA4254_STORES/olmo.record.sha256"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4296/src/;done
python3 ma4296/generate.py ma3984/upstream/zeros3.go "$tmp/unstamped.go" ma4296/src/zeros3_ma4296_stock_test.go ma4286/generate.py
python3 ma4296/tests.py ma4286/residual_test.go ma4296/src/zeros3_ma4296_replay_test.go
cp ma4254/carry/zeros3_ma4254_{fixture,bench}_test.go ma4296/src/
cd ma4296/src
gofmt -w "$tmp/unstamped.go" zeros3_ma4296_*_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go zeros3_ma42*test.go ../../ma4196/manifest.json);$GOMAXPROCS;$(sha256sum "$ZEROS3_MA4254_STORES"/*.record.sha256|cut -d' ' -f1);fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
targets='^Test(MA4296(ResidualModes|WindowMix|Affine)|MA4254Replay|DF45ProducerIdentity)$'
race_targets='^Test(MA4296(ResidualModes|WindowMix|Affine)|MA4254Replay)$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=410s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$race_targets" -count=1 -timeout=530s
for p in focus race;do
 test "$(grep -c 'MA4296 exact' "../raw/$p.log")" = 5
 test "$(grep -c 'MA4296 mix' "../raw/$p.log")" = 2
 test "$(grep -c 'MA4254 replay' "../raw/$p.log")" = 44
 grep -q '^--- PASS: TestMA4296Affine' "../raw/$p.log"
done
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3984/upstream/zeros3.go
forward=../candidate-exact-width-nrc-direct-reconstruction.patch
reverse=../reverse-exact-width-nrc-direct-reconstruction.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
git hash-object zeros3.go >../raw/engine.blob
printf '0\n' >../run.exit
