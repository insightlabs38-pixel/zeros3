#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2852/run.exit || exit 0
sha256sum -c ma2777/raw/archive-input.sha256
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export MA2777_ARCHIVES="$r/lr803/fixture"
export TMPDIR="$r/ma2852/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2852/src/;done
python3 ma2849/generate.py ma2667/stage/baseline.go ma2852/tmp/column.go
python3 ma2851/clip.py ma2852/tmp/column.go ma2852/tmp/clipped.go
python3 ma2852/buildgate.py ma2852/tmp/clipped.go ma2852/src/zeros3.go
gofmt -w ma2852/src/zeros3.go
cp ma2848/descriptor_test.go ma2852/churn_test.go ma2852/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2852/src/{zeros3.go,descriptor_test.go,churn_test.go})"
(cd ma2852/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2852/tmp/runner ma2852/run.sh)"
pair(){
 local s="$1" i="$2" j k
 local -a arms=(stock column no-open heat)
 for j in 0 1 2 3;do
  if ((i%2));then k=$(((i+4-j)%4));else k=$(((i+j)%4));fi
  env MA2852_SHAPE="$s" MA2852_PAIR="$i" MA2849_MODE="${arms[k]}" ma2852/tmp/runner -test.v -test.run '^TestMA2852SnapshotChurn$' -test.timeout=120s || return
 done
}
for s in stable-mid mixed-mid active-mid mixed-dense;do run_audit_pairs ma2852/raw 6 "$s" pair "$s";done
printf '0\n' >ma2852/run.exit
