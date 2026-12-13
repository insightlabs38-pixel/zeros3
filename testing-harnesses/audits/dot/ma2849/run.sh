#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2849/run.exit || exit 0
sha256sum -c ma2777/raw/archive-input.sha256
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export MA2777_ARCHIVES="$r/lr803/fixture"
export TMPDIR="$r/ma2849/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2849/src/;done
python3 ma2849/generate.py ma2667/stage/baseline.go ma2849/src/zeros3.go
gofmt -w ma2849/src/zeros3.go
cp ma2848/descriptor_test.go ma2849/lifetime_test.go ma2849/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2849/src/{zeros3.go,descriptor_test.go,lifetime_test.go})"
(cd ma2849/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2849/tmp/runner ma2849/run.sh)"
run_phase lifetime ma2849/raw/lifetime.log env MA2849_MODE=column ma2849/tmp/runner -test.v -test.run '^TestMA2849SiblingsAndReplace$' -test.timeout=140s
pair(){
 local shape="$1" i="$2" a
 local -a order=(stock column)
 if ((i%2));then order=(column stock);fi
 for a in "${order[@]}";do
  env MA2849_SHAPE="$shape" MA2849_MODE="$a" MA2849_PAIR="$i" ma2849/tmp/runner -test.v -test.run '^TestMA2849PublicationSequence$' -test.timeout=120s || return
 done
}
for s in mid dense;do run_audit_pairs ma2849/raw 6 "$s" pair "$s";done
printf '0\n' >ma2849/run.exit
