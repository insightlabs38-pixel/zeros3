#!/usr/bin/env bash
# page traces for sim: SET PACK OFF cap.sh "TRACES"  (lab-tr: the pin plus a log of acquire hits and fill requests)
. $(dirname $0)/lib.sh; start; net 0 0; R=$D/cap; mkdir -p $R $W/pt
for tr in $1; do rm -rf $R/store; cp -a $D/store $R/store
  for ph in 0 1; do F=$W/pt/$SET-${PACK:-65536}-$tr-$ph; rm -f $F
    L_PT=$F L_STORE=$R/store L_ARM=tr L_TRACE=$tr L_PHASE=$ph L_DISK_KIB=0 L_MEM_KIB=4096 $BIN/lab-tr -test.run '^TestDF165Run$' >$R/log 2>&1 || tail -3 $R/log; done; done
