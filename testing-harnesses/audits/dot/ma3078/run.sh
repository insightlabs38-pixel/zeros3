#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3078/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3078/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3078/src/;done
test ! -L ma3078/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
sha256sum -c lr847/archive.sha256
test ! -L ma3078/src/zeros3.go || unlink ma3078/src/zeros3.go
test "$(cat ma3073/run.exit)" = 0
python3 ma3078/generate.py ma3044/upstream/zeros3.go ma3078/src/zeros3.go ma3078/src/audit_pages_test.go
gofmt -w ma3078/src/{zeros3,audit_pages_test}.go
cd ma3078/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_pages_test.go ../../lr847/archive.sha256);$GOMAXPROCS"
run_phase replay ../raw/replay.log env MA3078_ARCHIVES="$r/lr735/fixture" go test -short -v -run '^TestMA3078CapturedPages$' -timeout=600s -count=1
grep -q 'MA3078 exact returned pages=' ../raw/replay.log
test "$(grep -c MA3078_PAIR ../raw/replay.log)" = 180
printf '0\n' >../run.exit
