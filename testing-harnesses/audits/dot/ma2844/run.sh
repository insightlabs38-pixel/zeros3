#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2844/run.exit || exit 0
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2844/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
sha256sum -c ma2835/inputs.sha256
sha256sum -c ma2777/raw/archive-input.sha256
export MA2777_ARCHIVES="$r/lr803/fixture"
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2844/src/;done
python3 ma2843/generate.py ma2667/stage/baseline.go ma2844/tmp/staged.go
python3 ma2844/hint.py ma2844/tmp/staged.go ma2844/src/zeros3.go
gofmt -w ma2844/src/zeros3.go
cp ma2844/load_test.go ma2777/archive_locator_test.go ma2844/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2844/src/{zeros3.go,load_test.go,archive_locator_test.go})"
[[ -x ma2844/tmp/runner ]] || rm -f -- ma2844/raw/build.log.build.sha256
(cd ma2844/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2844/tmp/runner ma2835/inputs.sha256 ma2844/run.sh recovery-pack-audit/run-pairs.sh)"
export MA2844_WIDE="$(awk 'NR==2{print $2}' ma2835/inputs.sha256)"
export MA2844_MID="$(awk 'NR==1{print $2}' ma2835/inputs.sha256)"
pair(){
 local shape="$1" i="$2" j k
 local -a arms=(stock trim inline hint)
 for j in 0 1 2 3;do
  if ((i%2));then k=$(((i+4-j)%4));else k=$(((i+j)%4));fi
  env MA2844_SHAPE="$shape" MA2844_PAIR="$i" MA2843_MODE="${arms[k]}" ma2844/tmp/runner -test.v -test.run '^TestMA2844PackWorkerSequence$' -test.timeout=120s || return
 done
}
for s in fresh-tiny wide-tiny wide-mid wide;do run_audit_pairs ma2844/raw 6 "$s" pair "$s";done
printf '0\n' >ma2844/run.exit
