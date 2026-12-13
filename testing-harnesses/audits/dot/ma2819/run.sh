#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2819/run.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2819/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2777_ARCHIVES="$r/lr803/fixture"
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
sha256sum -c ma2777/raw/archive-input.sha256
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2819/src/;done
python3 ma2819/generate.py ma2667/stage/baseline.go ma2819/src/zeros3.go
cp ma2819/verify_test.go ma2808/publish_test.go ma2777/archive_locator_test.go ma2819/src/
gofmt -w ma2819/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2819/src/{zeros3.go,verify_test.go,publish_test.go,archive_locator_test.go})"
(cd ma2819/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2819/tmp/runner ma2777/raw/archive-input.sha256 ma2819/run.sh)"
run_phase paired ma2819/raw/paired.log bash -c '
set -euo pipefail
for kind in raw-small compressed-small wide-last wide-mixed;do
 for i in {0..5};do
  if ((i%2));then arms=(sized stock);else arms=(stock sized);fi
  for a in "${arms[@]}";do
   env MA2819_SHAPE="$kind" MA2819_PAIR="$i" MA2819_MODE="$a" ma2819/tmp/runner -test.v -test.run "^TestMA2819VerifyBounds$" -test.timeout=100s
  done
 done
done'
printf '0\n' >ma2819/run.exit
