#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2835/run.exit || exit 0
mkdir -p ma2835/tmp
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72
test -s ma2835/inputs.sha256
sha256sum -c ma2835/inputs.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2835/ordinals.go ma2835/run.sh ma2835/inputs.sha256)"
[[ -x ma2835/tmp/bench ]] || rm -f -- ma2835/raw/build.log.build.sha256
run_phase build ma2835/raw/build.log go build -buildvcs=false -o ma2835/tmp/bench ma2835/ordinals.go
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2835/tmp/bench recovery-pack-audit/run-pairs.sh)"
pair() {
 local pack="$1" shape="$2" i="$3" j k
 local -a arms=(stock fixed anchored)
 for j in 0 1 2;do
    if ((i%2));then k=$(((i+3-j)%3));else k=$(((i+j)%3));fi
    ma2835/tmp/bench "$pack" "${arms[k]}" "$shape" "$i" || return
 done
}
while read -r digest path;do
 for s in point scan;do
  run_audit_pairs ma2835/raw 6 "${digest:0:12}-$s" pair "$path" "$s"
 done
done < ma2835/inputs.sha256
printf '0\n' >ma2835/run.exit
