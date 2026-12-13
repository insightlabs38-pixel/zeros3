#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2793/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2793/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2793_RELEASE="$r/ma2755/tmp/fixture-release" MA2793_TRACE="$r/ma2793/raw/record-trace.json"
test -f "$MA2793_RELEASE/.ma2755-ready"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2793/src/;done
cp "$owner" ma2793/src/zeros3.go
cp ma2793/real_trace_test.go ma2755/object_maintenance_test.go ma2793/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2793/src/{zeros3.go,object_maintenance_test.go,real_trace_test.go})"
(cd ma2793/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2793/tmp/runner "$MA2793_RELEASE/expected.json" ma2755/raw/input-archives.sha256)"
(cd "$MA2793_RELEASE";find store/packs store/bodies -type f -print0|sort -z|xargs -0 -r sha256sum) >ma2793/raw/input.sha256
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2793/raw/input.sha256)"
run_phase signed ma2793/raw/signed.log ma2793/tmp/runner -test.v -test.run '^TestMA2793RealArchivePlacement$' -test.timeout=120s
grep -q 'exact native signed archive reads=432' ma2793/raw/signed.log
(cd "$MA2793_RELEASE";sha256sum -c "$r/ma2793/raw/input.sha256") >ma2793/raw/unchanged.log
printf '0\n' >ma2793/run.exit
