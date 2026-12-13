#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2836/run.exit || exit 0
mkdir -p ma2836/tmp
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72
test -s ma2835/inputs.sha256
sha256sum -c ma2835/inputs.sha256
python3 ma2836/align.py ma2835/ordinals.go ma2836/tmp/ordinals.go
gofmt -w ma2836/tmp/ordinals.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2835/ordinals.go ma2836/align.py ma2836/tmp/ordinals.go ma2836/run.sh ma2835/inputs.sha256)"
[[ -x ma2836/tmp/bench ]] || rm -f -- ma2836/raw/build.log.build.sha256
run_phase build ma2836/raw/build.log go build -buildvcs=false -o ma2836/tmp/bench ma2836/tmp/ordinals.go
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2836/tmp/bench recovery-pack-audit/run-pairs.sh)"
pair() {
 local pack="$1" shape="$2" i="$3" j k
 local -a arms=(stock fixed44 raw40 anchored)
 for j in 0 1 2 3;do
    if ((i%2));then k=$(((i+4-j)%4));else k=$(((i+j)%4));fi
    ma2836/tmp/bench "$pack" "${arms[k]}" "$shape" "$i" || return
 done
}
while read -r digest path;do
 for s in point scan;do
  run_audit_pairs ma2836/raw 6 "${digest:0:12}-$s" pair "$path" "$s"
 done
done < ma2835/inputs.sha256
printf '0\n' >ma2836/run.exit
