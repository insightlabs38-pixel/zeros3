#!/usr/bin/env bash
# SET PACK OFF DISK_KIB life.sh "ARMS": TestDF165Life on copies of the store and of its remote.
D0=/tmp/w165/$SET-${PACK:-65536}; . $(dirname $0)/lib.sh
for arm in $1; do
  D=$D0/life-$arm; rm -rf $D; mkdir -p $D; cp -a $D0/store $D0/backend $D/; start; net ${RTT:-20} ${MBIT:-400}
  for ph in 0 1; do L_STORE=$D/store L_ARM=$arm L_PHASE=$ph L_DISK_KIB=${DISK_KIB:-65536} $BIN/lab-${arm%%.*} -test.run '^TestDF165Life$' -test.timeout 5m >$D/log 2>&1 || tail -5 $D/log; grep -a LIFE $D/log; done
  kill $B $P; wait 2>/dev/null
done
