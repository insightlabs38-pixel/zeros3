#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2787/run.exit || exit 0
test "$(cat ma2784/run.exit)" = 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2787/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2784_FIXTURE="$r/ma2784/tmp/signed-fixture" MA2784_MODE=stock MA2783_COUNT=1
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2787/src/;done
cp ma2784/src/zeros3.go ma2777/archive_locator_test.go ma2787/src/
python3 ma2787/harness.py ma2784/signed_pack_selection_test.go ma2787/src/native_cache_test.go
gofmt -w ma2787/src/native_cache_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2787/src/{zeros3.go,archive_locator_test.go,native_cache_test.go})"
(cd ma2787/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2787/tmp/runner ma2784/raw/input-files.sha256 ma2777/raw/archive-input.sha256)"
run_phase signed-count ma2787/raw/signed-count.log bash -c '
 set -euo pipefail
 for n in 0 2 32;do
  env ZEROS3_CHUNK_CACHE_MIB="$n" ma2787/tmp/runner -test.v -test.run "^TestMA2787SignedBodyCache$" -test.timeout=95s
 done'
(cd "$MA2784_FIXTURE";sha256sum -c "$r/ma2784/raw/input-files.sha256") >ma2787/raw/unchanged.log
printf '0\n' >ma2787/run.exit
