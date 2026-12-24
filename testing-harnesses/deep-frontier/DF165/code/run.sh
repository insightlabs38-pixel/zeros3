#!/usr/bin/env bash
# SET= PACK= OFF= DISK_KIB= RTT= MBIT= OUT= run.sh "TRACES" "ARMS" [SEEDS]: every trace from an empty cache, two phases
# with a process restart between them, arms interleaved. One JSON line per phase goes to OUT.
. $(dirname $0)/lib.sh; start; net ${RTT:-20} ${MBIT:-400}; R=$D/run; mkdir -p $R
for seed in ${3:-1}; do for tr in $1; do for arm in $2; do
  rm -rf $R/store; cp -a $D/store $R/store
  for ph in 0 1; do
    L_STORE=$R/store L_ARM=$arm L_TRACE=$tr L_PHASE=$ph L_SEED=$seed L_DISK_KIB=${DISK_KIB:-32768} L_MEM_KIB=${MEM_KIB:-4096} \
      $BIN/lab-${arm%%.*} -test.run '^TestDF165Run$' -test.timeout 10m >$R/log 2>&1 || { tail -5 $R/log; echo "FAIL $arm $tr $ph"; }
    grep -a '^LAB' $R/log | cut -c5- | sed "s/^{/{\"set\":\"$SET\",\"pack_kib\":${PACK:-65536},\"rtt\":${RTT:-20},\"mbit\":${MBIT:-400},/" >>${OUT:?}
  done; done; done; done
