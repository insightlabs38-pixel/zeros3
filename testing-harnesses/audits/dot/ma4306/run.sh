#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4276/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4306/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4306/{src,tmp/stores,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4306/src/;done
python3 ma4306/generate.py ma3984/upstream/zeros3.go ma4306/src/zeros3.go
cp ma4306/whole_test.go ma4306/src/zeros3_ma4306_whole_test.go
sed 's/ma4220SetCache/ma4306SetCache/g' ma4220/cache_test.go >ma4306/src/zeros3_ma4306_cache_test.go
export ZEROS3_MA4306_EXT4="$PWD/ma4306/tmp/stores" ZEROS3_MA4306_SOURCE="$PWD/ma4306/tmp/source.bin"
cp ma3984/upstream/zeros3.go "$ZEROS3_MA4306_SOURCE"
sha256sum "$ZEROS3_MA4306_SOURCE"|cut -d' ' -f1 >"$ZEROS3_MA4306_SOURCE.sha256"
cd ma4306/src
gofmt -w zeros3.go zeros3_ma4306_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json zeros3.go zeros3_ma4306_*_test.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" ../../run-tools/go-fixture-test.sh | cut -d' ' -f1)"
targets='^TestMA4306WholeRepack$'
run_phase focus ../raw/focus.log bash ../../run-tools/go-fixture-test.sh -short -v -run "$targets" -count=1 -timeout=480s
run_phase race ../raw/race.log bash ../../run-tools/go-fixture-test.sh -short -race -v -run "$targets" -count=1 -timeout=620s
for p in focus race;do
 test "$(grep -c 'MA4306 exact apply' "../raw/$p.log")" = 1
 test "$(grep -c 'MA4306 apply arm' "../raw/$p.log")" = 2
 test "$(grep -c 'MA4306 exact index scratch loads' "../raw/$p.log")" = 1
done
test "$(grep -c 'MA4306 dry ' ../raw/focus.log)" = 32
test "$(grep -c 'MA4306 dry ' ../raw/race.log)" = 8
printf '0\n' >../run.exit
