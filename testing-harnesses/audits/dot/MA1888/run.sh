#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1888/run.exit ] || exit 0
test "$(cat ma1885/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
cp ma1885/src/{zeros3.go,audit_fixture_test.go} ma1888/src/
cp ma1888/ma1888_test.go ma1888/src/
gofmt -w ma1888/src/ma1888_test.go
(cd ma1888/src
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum *.go);$GOMAXPROCS"
 if [ ! -s ../tmp/candidate.test ];then rm -f ../raw/compile.log.compile.sha256;fi
 run_phase compile ../raw/compile.log go test -c -o ../tmp/candidate.test zeros3.go ma1888_test.go audit_fixture_test.go
)
cpus="$(python3 -c 'import os; x=sorted(os.sched_getaffinity(0)); assert len(x)>=2; print(",".join(map(str,x[:2])))')"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1888/src/*.go ma1775/tmp/ssa.tar);$GOMAXPROCS;$GOGC;$cpus"
for round in 0 1 2 3;do
 for j in 0 1;do
  if [ "$(((j+round)%2))" = 0 ];then lane=raw;else lane=deflate;fi
  for step in 0 1;do
   split="$(((step+round)%2))"
   for piece in 0 1;do
    budget="$((524288*((piece+round+split)%2)))"
    label="probe-$lane-$round-$split-$budget"
    run_phase "$label" "ma1888/raw/$label.log" taskset -c "$cpus" env MA1888_SEPARATE="$split" MA1885_YIELD_BYTES="$budget" LR596_CORPUS="$PWD/ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/ma1888/tmp" MA1879_LAYOUT="$lane" "ma1888/tmp/candidate.test" -test.short -test.v -test.run '^TestMA1888SharedOrSeparateVerify$' -test.timeout 120s
    test "$(grep -c 'MA1888 row' "ma1888/raw/$label.log")" = 1
   done
  done
 done
done
for f in ma1888/raw/probe-*.log;do printf '%s ' "${f##*/}";grep 'MA1888 row' "$f";done >ma1888/raw/native.log
printf '0\n' >ma1888/run.exit
