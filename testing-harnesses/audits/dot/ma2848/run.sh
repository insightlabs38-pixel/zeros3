#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2848/run.exit || exit 0
sha256sum -c ma2777/raw/archive-input.sha256
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export MA2777_ARCHIVES="$r/lr803/fixture"
export TMPDIR="$r/ma2848/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2848/src/;done
cp ma2667/stage/baseline.go ma2848/src/zeros3.go
cp ma2848/descriptor_test.go ma2848/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2848/src/{zeros3.go,descriptor_test.go})"
(cd ma2848/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2848/tmp/runner ma2848/run.sh)"
pair(){
 local shape="$1" i="$2" j k
 local -a arms=(stock sig map)
 for j in 0 1 2;do
   if ((i%2));then k=$(((i+3-j)%3));else k=$(((i+j)%3));fi
   env MA2848_SHAPE="$shape" MA2848_MODE="${arms[k]}" MA2848_PAIR="$i" ma2848/tmp/runner -test.v -test.run '^TestMA2848DescriptorCosts$' -test.timeout=120s || return
 done
}
for s in tiny mid dense-miss dense-mixed dense-hit;do run_audit_pairs ma2848/raw 6 "$s" pair "$s";done
printf '0\n' >ma2848/run.exit
