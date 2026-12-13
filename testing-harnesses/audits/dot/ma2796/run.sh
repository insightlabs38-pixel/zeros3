#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
for _ in {1..480};do
 [[ ! -f ma2792/run.exit ]] || break
 sleep 8
done
test "$(cat ma2792/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2796/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB ZEROS3_PACK_WINDOWS=1 ZEROS3_LOCATOR_RESIDENT=32768 MA2792_WINDOW=stock
export MA2777_ARCHIVES="$r/lr803/fixture" MA2784_FIXTURE="$r/ma2784/tmp/signed-fixture" MA2788_FIXTURE="$r/ma2788/tmp/wide-fixture"
test -f "$MA2788_FIXTURE/.ma2788-ready"
export AUDIT_INPUT_KEY="$(sha256sum ma2792/{tmp/runner,generate.py} ma2784/raw/input-files.sha256 ma2788/raw/input-wide.sha256 ma2777/raw/archive-input.sha256 ma2796/run.sh)"
run_phase counts ma2796/raw/counts.log bash -c '
 set -euo pipefail
 for type in Tiny Wide;do
  for q in 4096 16384 65536 131072;do
   for p in 0 1 2;do
    env ZEROS3_CHUNK_CACHE_MIB=0 MA2792_TRACE=1 MA2792_QUANTUM="$q" MA2792_PAIR="count-$p-q$q" ma2792/tmp/runner -test.v -test.run "^TestMA2792Signed${type}$" -test.timeout=120s
   done
  done
 done'
run_phase paired ma2796/raw/paired.log bash -c '
 set -euo pipefail
 quanta=(131072 4096 16384 65536); offsets=(0 1 3 2)
 for type in Tiny Wide;do
  for n in 0 32;do
   for p in {0..5};do
    for off in "${offsets[@]}";do
     q="${quanta[$(((p+off)%4))]}"
     env ZEROS3_CHUNK_CACHE_MIB="$n" MA2792_QUANTUM="$q" MA2792_PAIR="$p-q$q" ma2792/tmp/runner -test.v -test.run "^TestMA2792Signed${type}$" -test.timeout=120s
    done
   done
  done
 done'
printf '0\n' >ma2796/run.exit
