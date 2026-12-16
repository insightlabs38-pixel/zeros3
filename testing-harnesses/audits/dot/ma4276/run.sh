#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4260/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test "$(git hash-object ma4260/src/zeros3.go)" = 5988bcff47c8550843e5c04ff89de5d1353218fd
test ! -f ma4276/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4276/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4276/src/;done
python3 ma4276/generate.py ma4260/src/zeros3.go ma4276/src/zeros3.go
cp ma4276/whole_test.go ma4276/src/zeros3_ma4276_whole_test.go
sed 's/ma4220SetCache/ma4276SetCache/g' ma4220/cache_test.go >ma4276/src/zeros3_ma4276_cache_test.go
export ZEROS3_MA4276_EXT4="$PWD/ma4276/tmp/stores" ZEROS3_MA4276_SOURCE="$PWD/ma4276/tmp/source.bin"
cp ma3984/upstream/zeros3.go "$ZEROS3_MA4276_SOURCE"
sha256sum "$ZEROS3_MA4276_SOURCE"|cut -d' ' -f1 >"$ZEROS3_MA4276_SOURCE.sha256"
cd ma4276/src
gofmt -w zeros3.go zeros3_ma4276_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go zeros3_ma4276_*_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
targets='^TestMA4276WholeRepack$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=480s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=620s
for p in focus race;do
 test "$(grep -c 'MA4276 exact apply' "../raw/$p.log")" = 1
 test "$(grep -c 'MA4276 apply arm' "../raw/$p.log")" = 2
done
test "$(grep -c 'MA4276 dry ' ../raw/focus.log)" = 32
test "$(grep -c 'MA4276 dry ' ../raw/race.log)" = 8
printf '0\n' >../run.exit
