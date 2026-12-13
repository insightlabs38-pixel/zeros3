#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2837/run.exit || exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72
mkdir -p ma2837/tmp
sha256sum -c ma2837/inputs.sha256
python3 ma2836/align.py ma2835/ordinals.go ma2837/tmp/geometry.go
sed -i 's/^func main()/func ordinalBench()/' ma2837/tmp/geometry.go
cp ma2837/file_trial.go ma2837/tmp/
gofmt -w ma2837/tmp/geometry.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2837/tmp/{geometry.go,file_trial.go} ma2837/run.sh ma2837/inputs.sha256)"
[[ -x ma2837/tmp/bench ]] || rm -f -- ma2837/raw/build.log.build.sha256
(cd ma2837/tmp;run_phase build ../raw/build.log go build -buildvcs=false -o bench geometry.go file_trial.go)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2837/tmp/bench recovery-pack-audit/run-pairs.sh)"
pair() {
 local pack="$1" i="$2" a
 local -a order=(stock raw40)
 if ((i%2));then order=(raw40 stock);fi
 for a in "${order[@]}";do ma2837/tmp/bench "$pack" "$a" "$i" || return;done
}
while read -r digest path;do run_audit_pairs ma2837/raw 6 "${digest:0:12}" pair "$path";done <ma2837/inputs.sha256
printf '0\n' >ma2837/run.exit
