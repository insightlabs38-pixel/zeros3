#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f lr849/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr849/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr849/src/;done
test ! -L lr849/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
sha256sum -c lr847/archive.sha256
cp ma3044/upstream/zeros3.go lr849/src/zeros3.go
cp lr849/units_test.go lr849/src/audit_unit_test.go
gofmt -w lr849/src/audit_unit_test.go
cd lr849/src
export LR849_ARCHIVES="$r/lr735/fixture"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_unit_test.go ../../lr847/archive.sha256);$GOMAXPROCS"
run_phase replay ../raw/replay.log go test -short -v -run '^TestLR849Units$' -timeout=700s -count=1
grep -q 'LR849 exact authenticated frames and reconstructed shadows' ../raw/replay.log
test "$(grep -c LR849_UNIT ../raw/replay.log)" = 12
test "$(grep -c LR849_GROUPED ../raw/replay.log)" = 3
printf '0\n' >../run.exit
