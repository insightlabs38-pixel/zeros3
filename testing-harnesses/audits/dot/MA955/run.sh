#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma955/run.exit ] && [ "$(cat ma955/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; printf "%s\n" "$r" >ma955/run.exit.pending; mv ma955/run.exit.pending ma955/run.exit' EXIT
test "$(cat ma952/run.exit)" = 0
sha256sum -c ma952/raw/{base,candidate}.bin-sha >ma955/raw/binary-pins.txt
sha256sum -c ma952/raw/fixture-pins.txt >ma955/raw/fixture-pins.txt
export GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB
for r in {0..7};do
 if ((r%2==0));then families=(git libarchive);else families=(libarchive git);fi
 for f in "${families[@]}";do
  if (((r/2)%2==0));then kinds=(manifest explicit-file);else kinds=(explicit-file manifest);fi
  for kind in "${kinds[@]}";do
   parity=$r; if [[ $f == libarchive ]];then parity=$((parity+1));fi; if [[ $kind == explicit-file ]];then parity=$((parity+1));fi; if ((parity%2==0));then arms=(base candidate);else arms=(candidate base);fi
   for arm in "${arms[@]}";do
    out="ma955/raw/$r.$f.$kind.$arm.log"
    if [ -s "$out" ];then continue;fi
    (cd ma952/"$arm";"../$arm.test" -test.v -test.short -test.run "^TestMA952GitConstruct$/^$f$/^$kind$" -test.timeout=40s) >"$out.pending" 2>&1
    test "$(grep -c 'MA952 name=' "$out.pending")" = 1
    mv "$out.pending" "$out"
   done
  done
 done
done
