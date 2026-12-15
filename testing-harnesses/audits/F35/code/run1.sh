#!/bin/bash
# F35 single run: fresh copy of fixture FIX, server (BIN) in f35srv (cpus 0-2), open-loop f35load on cpu 3.
# Env: NAME FIX BIN BG(none|maint) RATE DUR MIX SEED WARM LGX(extra load flags) SRVENV EXTRA(serve flags) STOREDIR(parent dir for the store copy)
set -u
W=/home/user/f35/work; RUN=${RUNROOT:-$W/runs}/$NAME; SD=${STOREDIR:-/home/user/f35/scratch}
rm -rf $RUN; mkdir -p $RUN $SD
rm -rf $SD/store; cp -a $FIX $SD/store
sync; echo 3 > /proc/sys/vm/drop_caches
case ${BG:-none} in
  none) MF="-maintenance off";;
  maint) MF="-maintenance all -maintenance-interval 0";;
esac
SRVENV="F35_LAB_OUT=$RUN/samples.jsonl ${SRVENV:-}" $W/code/srv.sh $SD/store $BIN $MF ${EXTRA:-} > $RUN/srv.log 2>&1 &
SPID=$!
for i in $(seq 1 300); do curl -s -o /dev/null 127.0.0.1:19501/status && break; sleep 0.1; done
LG() { sh -c "echo \$\$ > /sys/fs/cgroup/cpuset/f35cli/tasks; exec /home/user/f35/bin/f35load -bucket f35 -endpoint http://127.0.0.1:19500 $*"; }
LG -rate ${RATE} -dur ${WARM:-5}s -mix ${MIX} -seed 999 -prefix warm/ ${LGX:-} > $RUN/warm.json 2>$RUN/warm.err
if [ "${BG:-none}" = maint ]; then (while kill -0 $SPID 2>/dev/null; do curl -s 127.0.0.1:19501/maint >/dev/null; sleep 1; done) & KP=$!; else KP=; fi
curl -s 127.0.0.1:19501/status > $RUN/status_start.json
LG -rate ${RATE} -dur ${DUR}s -mix ${MIX} -seed ${SEED:-1} -prefix ${PREFIX:-r/} ${LGX:-} -out $RUN/req.csv ${PL--putlog $RUN/puts.log} > $RUN/load.json 2>$RUN/load.err
curl -s 127.0.0.1:19501/status > $RUN/status_end.json
[ "${ORACLE:-1}" = 1 ] && LG -mode verify -putlog $RUN/puts.log > $RUN/oracle.json 2>$RUN/oracle.err
[ -n "$KP" ] && kill $KP 2>/dev/null
kill -TERM $SPID 2>/dev/null; wait $SPID 2>/dev/null
pkill -f "serve -addr 127.0.0.1:19500" 2>/dev/null
# post-freeze fix 1: wait until the server process has really exited (its deferred
# store close and segment seal run after "shutdown complete"), so nothing below
# (du, offline verify, deleting the copy) races a live process.
for i in $(seq 1 600); do pgrep -f "serve -addr 127.0.0.1:19500" >/dev/null || break; sleep 0.1; done
pgrep -f "serve -addr 127.0.0.1:19500" >/dev/null && { echo "server still running after 60 s" >> $RUN/srv.log; pkill -9 -f "serve -addr 127.0.0.1:19500"; sleep 1; }
du -sb $SD/store | cut -f1 > $RUN/store_bytes_end
if [ -n "${VERIFY_STORE:-}" ]; then $BIN verify -deep -store $SD/store > $RUN/store_verify.txt 2>&1; echo "store_verify_exit=$?" >> $RUN/store_verify.txt; fi
[ -n "${KEEP:-}" ] && mv $SD/store $RUN/store || rm -rf $SD/store
cat $RUN/load.json
