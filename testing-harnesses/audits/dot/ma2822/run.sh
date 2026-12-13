#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2822/run.exit || exit 0
. ./run-tools/run_phase.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2822/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2777_ARCHIVES="$r/lr803/fixture"
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
sha256sum -c ma2777/raw/archive-input.sha256
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2822/src/;done
python3 ma2822/generate.py ma2667/stage/baseline.go ma2822/src/zeros3.go
cp ma2822/verify_test.go ma2808/publish_test.go ma2777/archive_locator_test.go ma2822/src/
gofmt -w ma2822/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2822/src/{zeros3.go,verify_test.go,publish_test.go,archive_locator_test.go})"
(cd ma2822/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2822/tmp/runner ma2777/raw/archive-input.sha256 ma2822/run.sh)"
run_phase paired ma2822/raw/paired.log bash -c '
set -euo pipefail
for v in 1 2;do
for kind in raw-small raw-dense compressed-small wide-last;do
 for i in {0..5};do
  if ((i%2));then arms=(peek stock);else arms=(stock peek);fi
  for a in "${arms[@]}";do
   env ZEROS3_PACK_FORMAT="$v" MA2822_SHAPE="$kind" MA2822_PAIR="$i" MA2822_MODE="$a" ma2822/tmp/runner -test.v -test.run "^TestMA2822Verifier$" -test.timeout=100s
  done
 done
done
done'
printf '0\n' >ma2822/run.exit
