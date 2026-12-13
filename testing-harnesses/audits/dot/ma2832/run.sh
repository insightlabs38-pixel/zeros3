#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2832/run.exit || exit 0
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2832/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2832/src/;done
python3 ma2832/generate.py ma2667/stage/baseline.go ma2832/src/zeros3.go
cp ma2832/hide_test.go ma2832/src/
gofmt -w ma2832/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2832/src/{zeros3.go,hide_test.go})"
(cd ma2832/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2832/tmp/runner ma2832/run.sh)"
hide_pair() {
 local shape="$1" i="$2" j k
 local -a arms=(stock empty pending)
 for j in 0 1 2;do
  if ((i%2));then k=$(((i+3-j)%3));else k=$(((i+j)%3));fi
  env MA2832_MODE="${arms[k]}" MA2832_SHAPE="$shape" MA2832_PAIR="$i" ma2832/tmp/runner -test.v -test.run '^TestMA2832GenerationHide$' -test.timeout=90s || return
 done
}
for s in tiny-empty empty pending mixed;do run_audit_pairs ma2832/raw 6 "$s" hide_pair "$s";done
printf '0\n' >ma2832/run.exit
