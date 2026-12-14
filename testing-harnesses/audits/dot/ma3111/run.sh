#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3111/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3111/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3111/src/;done
test ! -L ma3111/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
cp ma3044/upstream/zeros3.go ma3111/src/zeros3.go
cp ma3111/history_pages_test.go ma3111/src/audit_history_pages_test.go
gofmt -w ma3111/src/audit_history_pages_test.go
(cd lr737/fixture; sha256sum -c ../raw/archives.sha256)
(cd lr735/fixture; sha256sum -c ../raw/archives.sha256)
export MA3111_FIXTURES="$r"
cd ma3111/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_history_pages_test.go ../../lr737/raw/archives.sha256 ../../lr735/raw/archives.sha256);$GOMAXPROCS"
run_phase replay ../raw/replay.log go test -short -v -run '^TestMA3111ReleaseHistoryPages$' -timeout=850s -count=1
test "$(grep -c MA3111_LANE ../raw/replay.log)" = 15
grep -q 'MA3111 exact release archive page layouts=15 checked point decodes=1920' ../raw/replay.log
printf '0\n' >../run.exit
