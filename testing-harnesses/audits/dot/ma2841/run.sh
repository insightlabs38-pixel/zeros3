#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
. ./run-tools/run_phase.sh
. ./recovery-pack-audit/run-pairs.sh
test ! -f ma2841/run.exit || exit 0
test ! -f run-tools/cache-reclaim.py || python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2841/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
sha256sum -c ma2835/inputs.sha256
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2841/src/;done
cp ma2667/stage/baseline.go ma2841/src/zeros3.go
cp ma2841/physical_test.go ma2841/src/
python3 ma2840/scan.py ma2667/stage/baseline.go ma2841/src/lab_scan_test.go
gofmt -w ma2841/src/lab_scan_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2841/src/{zeros3.go,physical_test.go,lab_scan_test.go})"
[[ -x ma2841/tmp/runner ]] || rm -f -- ma2841/raw/build.log.build.sha256
(cd ma2841/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2841/tmp/runner ma2835/inputs.sha256 ma2841/run.sh recovery-pack-audit/run-pairs.sh)"
pair(){
 local p="$1" kind="$2" i="$3" arm
 local -a order=(stock raw40)
 if ((i%2));then order=(raw40 stock);fi
 for arm in "${order[@]}";do
   env MA2841_INPUT="$p" MA2841_KIND="$kind" MA2841_MODE="$arm" MA2841_PAIR="$i" ma2841/tmp/runner -test.v -test.run '^TestMA2841DirectLocator$' -test.timeout=180s || return
 done
}
while read -r digest path;do
 for k in layout locator;do run_audit_pairs ma2841/raw 6 "${digest:0:12}-$k" pair "$path" "$k";done
done <ma2835/inputs.sha256
printf '0\n' >ma2841/run.exit
