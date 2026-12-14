#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3120/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3120/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3120/src/;done
test ! -L ma3120/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
cp ma3044/upstream/zeros3.go ma3120/src/zeros3.go
cp ma3120/history_pages_test.go ma3120/src/audit_history_pages_test.go
gofmt -w ma3120/src/audit_history_pages_test.go
printf "%s  %s\n" 7efaccde8c5a6b2968bad6ce0fe60e19b6e10701a12fce948c2bf79bac8a11e9 lr752/tmp/cmake-4.2.3.tar.gz | sha256sum -c
(cd lr735/fixture; sha256sum -c ../raw/archives.sha256)
export MA3120_FIXTURES="$r"
cd ma3120/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_history_pages_test.go ../../lr752/tmp/cmake-4.2.3.tar.gz ../../lr735/raw/archives.sha256);$GOMAXPROCS"
run_phase replay ../raw/replay.log go test -short -v -run '^TestMA3120ReleaseHistoryPages$' -timeout=850s -count=1
test "$(grep -c MA3120_LANE ../raw/replay.log)" = 6
grep -q 'MA3120 exact release archive page layouts=6 checked point decodes=3072' ../raw/replay.log
printf '0\n' >../run.exit
