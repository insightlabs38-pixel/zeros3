#!/usr/bin/env bash
# SET PACK OFF verify.sh "ARMS" "MIB...": verify -deep at 20 ms / 400 Mbit with memory and disk caches of MIB each, first with an empty
# cache, then again with what it left.
. $(dirname $0)/lib.sh; start; net ${RTT:-20} ${MBIT:-400}; R=$D/ver; mkdir -p $R
for m in $2; do for a in $1; do rm -rf $R/store; cp -a $D/store $R/store; for n in 1 2; do
  g0=$(curl -s http://127.0.0.1:$CPORT/stats)
  t0=$(date +%s%N); ZEROS3_REMOTE_CACHE_MIB=$m ZEROS3_REMOTE_DISK_CACHE_MIB=$m $BIN/z-$a verify -store $R/store -deep -json >$R/out 2>&1; rc=$?
  t1=$(date +%s%N); g1=$(curl -s http://127.0.0.1:$CPORT/stats)
  python3 -c "import json,sys
a,b=json.loads(sys.argv[1]),json.loads(sys.argv[2]); print('$a mib=$m pass=$n rc=$rc', round(($t1-$t0)/1e9,2),'s', {k:b[k]-a[k] for k in b if isinstance(b[k],(int,float))}, 'alloc', '$(du -sm $R/store/remote-cache | cut -f1)')" "$g0" "$g1"
done; done; done
