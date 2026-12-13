#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2833/run.exit || exit 0
sha256sum -c ma2777/raw/archive-input.sha256
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export MA2777_ARCHIVES="$r/lr803/fixture"
export TMPDIR="$r/ma2833/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
true
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944

for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2833/src/;done
python3 ma2832/generate.py ma2667/stage/baseline.go ma2833/src/zeros3.go
cp ma2833/reload_test.go ma2777/archive_locator_test.go ma2833/src/
gofmt -w ma2833/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2833/src/{zeros3.go,reload_test.go,archive_locator_test.go})"
(cd ma2833/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2833/tmp/runner ma2833/run.sh)"
reload_pair() {
 local packs="$1" i="$2" arm
 local -a arms=(stock empty)
 if ((i%2));then arms=(empty stock);fi
 for arm in "${arms[@]}";do
   env MA2833_PACKS="$packs" MA2833_PAIR="$i" MA2832_MODE="$arm" ma2833/tmp/runner -test.v -test.run '^TestMA2833Reload$' -test.timeout=100s || return
 done
}
for packs in 192 2048;do
 run_audit_pairs ma2833/raw 6 "packs-$packs" reload_pair "$packs"
done
printf '0\n' >ma2833/run.exit
