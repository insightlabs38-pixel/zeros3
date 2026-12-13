#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2842/run.exit || exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72
mkdir -p ma2842/tmp
sha256sum -c ma2837/inputs.sha256
python3 ma2836/align.py ma2835/ordinals.go ma2842/tmp/geometry.go
sed -i 's/^func main()/func ordinalBench()/' ma2842/tmp/geometry.go
sed -e 's/^func main()/func archivedWarmProbe()/' ma2837/file_trial.go >ma2842/tmp/file_trial.go
cp ma2842/headers.go ma2842/tmp/
gofmt -w ma2842/tmp/geometry.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2842/tmp/{geometry.go,file_trial.go,headers.go} ma2842/run.sh ma2837/inputs.sha256)"
[[ -x ma2842/tmp/bench ]] || rm -f -- ma2842/raw/build.log.build.sha256
(cd ma2842/tmp;run_phase build ../raw/build.log go build -buildvcs=false -o bench geometry.go file_trial.go headers.go)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2842/tmp/bench recovery-pack-audit/run-pairs.sh)"
file_pair() {
 local p="$1" i="$2" j k
 local -a arms=(stock raw40 raw12)
 for j in 0 1 2;do
   if ((i%2));then k=$(((i+3-j)%3));else k=$(((i+j)%3));fi
   ma2842/tmp/bench "$p" "${arms[k]}" "$i" || return
 done
}
while read -r digest path;do run_audit_pairs ma2842/raw 6 "${digest:0:12}" file_pair "$path";done <ma2837/inputs.sha256
printf '0\n' >ma2842/run.exit
