#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2868/run.exit || exit 0
. ./run-tools/run_phase.sh
b="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$b"' EXIT
export TMPDIR="$r/ma2868/tmp" GOTMPDIR="$b" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" ZEROS3_CHUNK_CACHE_MIB=0
if [[ ! -s ma2864/src/zeros3.go ]];then
 test -s ma2864/sealed-dense-locator-fence.patch && test -s ma2864/raw/engine.blob
 mkdir -p ma2864/src
 for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2864/src/;done
 cp ma2667/stage/baseline.go ma2864/src/zeros3.go
 patch --batch --fuzz=0 ma2864/src/zeros3.go < ma2864/sealed-dense-locator-fence.patch
 cp ma2864/reopen_test.go ma2864/split_test.go ma2777/archive_locator_test.go ma2864/src/
 gofmt -w ma2864/src/{reopen,split}_test.go
fi
cd ma2864/src
test "$(git hash-object zeros3.go)" = "$(cat ../raw/engine.blob)"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go);$GOMAXPROCS"
rund='TestDF21LocatorRunsDifferential|TestDF21LocatorRunsStalePack|TestDF21LocatorRunsLifecycle|TestDF52LocatorRunKeepsFormat|TestLocator_ReloadNeverExposesPartialIndex'
run_phase normal "$r/ma2868/raw/normal.log" go test -short -v -run "^($rund)$" -timeout=240s -count=1
run_phase race "$r/ma2868/raw/race.log" go test -race -short -v -run "^($rund)$" -timeout=290s -count=1
printf '0\n' >"$r/ma2868/run.exit"
