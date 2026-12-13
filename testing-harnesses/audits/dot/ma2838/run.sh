#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2838/run.exit || exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72
mkdir -p ma2838/tmp
sha256sum -c ma2837/inputs.sha256
python3 ma2836/align.py ma2835/ordinals.go ma2838/tmp/geometry.go
sed -i 's/^func main()/func ordinalBench()/' ma2838/tmp/geometry.go
python3 ma2838/window.py ma2837/file_trial.go ma2838/tmp/file_trial.go
gofmt -w ma2838/tmp/file_trial.go
gofmt -w ma2838/tmp/geometry.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2838/tmp/{geometry.go,file_trial.go} ma2838/run.sh ma2837/inputs.sha256)"
[[ -x ma2838/tmp/bench ]] || rm -f -- ma2838/raw/build.log.build.sha256
(cd ma2838/tmp;run_phase build ../raw/build.log go build -buildvcs=false -o bench geometry.go file_trial.go)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2838/tmp/bench recovery-pack-audit/run-pairs.sh)"
pair() {
 local pack="$1" shape="$2" i="$3" j k
 local -a order=(stock-direct raw40-direct stock-window raw40-window)
 for j in 0 1 2 3;do
  if ((i%2));then k=$(((i+4-j)%4));else k=$(((i+j)%4));fi
  ma2838/tmp/bench "$pack" "${order[k]}" "$i" "$shape" || return
 done
}
while read -r digest path;do
 for shape in uniform clustered;do
  run_audit_pairs ma2838/raw 6 "${digest:0:12}-$shape" pair "$path" "$shape"
 done
done <ma2837/inputs.sha256
printf '0\n' >ma2838/run.exit
