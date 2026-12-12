#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1885/run.exit ] || exit 0
test "$(cat ma1879/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
cp ma1863/src/zeros3.go ma1885/src/
python3 ma1885/generate.py ma1885/src/zeros3.go
cp ma1879/candidate/{ma1879_test.go,audit_fixture_test.go} ma1885/src/
gofmt -w ma1885/src/zeros3.go
(cd ma1885/src
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum *.go);$GOMAXPROCS"
 if [ ! -s ../tmp/candidate.test ];then rm -f ../raw/compile.log.compile.sha256;fi
 run_phase compile ../raw/compile.log go test -c -o ../tmp/candidate.test zeros3.go ma1879_test.go audit_fixture_test.go
)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1885/src/*.go ma1775/tmp/ssa.tar);$GOMAXPROCS;$GOGC"
budgets=(0 524288 2097152)
for round in 0 1 2 3; do
 for j in 0 1; do
  if [ "$(((j+round)%2))" = 0 ]; then lane=raw; else lane=deflate; fi
  for step in 0 1 2; do
   arm="${budgets[$(((step+round)%3))]}"
   label="probe-$lane-$round-$arm"
   run_phase "$label" "ma1885/raw/$label.log" env MA1885_YIELD_BYTES="$arm" LR596_CORPUS="$PWD/ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/ma1885/tmp" MA1879_LAYOUT="$lane" "ma1885/tmp/candidate.test" -test.short -test.v -test.run '^TestMA1879AbsoluteArrivalsWithReaders$' -test.timeout 120s
   test "$(grep -c 'MA1879 row' "ma1885/raw/$label.log")" = 1
  done
 done
done
for f in ma1885/raw/probe-*.log;do printf '%s ' "${f##*/}";grep 'MA1879 row' "$f";done >ma1885/raw/native.log
printf '0\n' >ma1885/run.exit
