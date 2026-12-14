#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3094/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3094/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3094/src/;done
test ! -L ma3094/src/zeros3.go
test "$(cat lr849/run.exit)" = 0
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
cp ma3044/upstream/zeros3.go ma3094/src/zeros3.go
cp ma3094/compact_test.go ma3094/src/audit_compact_test.go
gofmt -w ma3094/src/audit_compact_test.go
cd ma3094/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_compact_test.go);$GOMAXPROCS"
run_phase replay ../raw/replay.log go test -short -v -run '^TestMA3094J2CompactShadow$' -timeout=700s -count=1
test "$(grep -c MA3094_GROUP ../raw/replay.log)" = 4
test "$(grep -c 'MA3094 exact mixed replay' ../raw/replay.log)" = 4
printf '0\n' >../run.exit
