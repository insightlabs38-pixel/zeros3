#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2843/run.exit || exit 0
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2843/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
sha256sum -c ma2835/inputs.sha256
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2843/src/;done
python3 ma2843/generate.py ma2667/stage/baseline.go ma2843/src/zeros3.go
gofmt -w ma2843/src/zeros3.go
cp ma2843/digest_test.go ma2843/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2843/src/{zeros3.go,digest_test.go})"
[[ -x ma2843/tmp/runner ]] || rm -f -- ma2843/raw/build.log.build.sha256
(cd ma2843/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2843/tmp/runner ma2835/inputs.sha256 ma2843/run.sh recovery-pack-audit/run-pairs.sh)"
p="$(awk 'NR==2{print $2}' ma2835/inputs.sha256)"
for a in stock trim inline;do
 run_phase "$a-exact" "ma2843/raw/$a-exact.log" env MA2843_MODE="$a" ma2843/tmp/runner -test.v -test.run '^TestMA2843RegularDuplicate$' -test.timeout=80s
done
pair(){
 local shape="$1" i="$2" j k
 local -a arms=(stock trim inline)
 for j in 0 1 2;do
  if ((i%2));then k=$(((i+3-j)%3));else k=$(((i+j)%3));fi
  env MA2843_INPUT="$p" MA2843_SHAPE="$shape" MA2843_MODE="${arms[k]}" MA2843_PAIR="$i" ma2843/tmp/runner -test.v -test.run '^TestMA2843DigestCosts$' -test.timeout=120s || return
 done
}
for s in fresh-tiny wide-tiny wide-mid large;do run_audit_pairs ma2843/raw 6 "$s" pair "$s";done
printf '0\n' >ma2843/run.exit
