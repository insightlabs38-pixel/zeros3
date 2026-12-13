#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2850/run.exit || exit 0
test -f ma2849/run.exit
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum -c ma2777/raw/archive-input.sha256
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export MA2777_ARCHIVES="$r/lr803/fixture"
export TMPDIR="$r/ma2850/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2850/src/;done
python3 ma2849/generate.py ma2667/stage/baseline.go ma2850/src/zeros3.go
gofmt -w ma2850/src/zeros3.go
cp ma2850/publish_test.go ma2777/archive_locator_test.go ma2850/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2850/src/{zeros3.go,publish_test.go,archive_locator_test.go})"
(cd ma2850/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2850/tmp/runner ma2850/run.sh)"
pair(){
 local i="$1" j k arm mode
 local -a order=(stock placebo column)
 for j in 0 1 2;do
  if ((i%2));then k=$(((i+3-j)%3));else k=$(((i+j)%3));fi
  arm="${order[k]}";mode="$arm";if [[ "$arm" == placebo ]];then mode=stock;fi
  env MA2850_MODE="$arm" MA2850_PAIR="$i" MA2849_MODE="$mode" ma2850/tmp/runner -test.v -test.run '^TestMA2850PhysicalPublish$' -test.timeout=160s || return
 done
}
run_audit_pairs ma2850/raw 6 physical pair
printf '0\n' >ma2850/run.exit
