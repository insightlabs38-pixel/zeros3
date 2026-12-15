#!/bin/bash
# F35 kill test (FROZEN section 6): fresh copy of FIX, server BIN (+SRVENV arm), open-loop load MIX at RATE for DUR s
# with a PUT log; SIGKILL the server at KILLAT s; reopen the same store; oracle with -inflight (acked PUTs must be
# present and current; an unacked PUT may or may not have landed); clean shutdown; offline verify -deep.
# Records process-kill evidence only (page cache survives): not power loss.
set -u
W=/home/user/f35/work; RUN=$W/kill/$NAME; SD=/home/user/f35/scratch
rm -rf $RUN; mkdir -p $RUN; rm -rf $SD/store; cp -a ${FIX:-/home/user/f35/fix/F1} $SD/store
sync; echo 3 > /proc/sys/vm/drop_caches
LG() { sh -c "echo \$\$ > /sys/fs/cgroup/cpuset/f35cli/tasks; exec /home/user/f35/bin/f35load -bucket f35 -endpoint http://127.0.0.1:19500 $*"; }
up() { SRVENV="${SRVENV:-}" $W/code/srv.sh $SD/store $BIN -maintenance ${MAINT:-off} > $RUN/srv$1.log 2>&1 &
  for i in $(seq 1 600); do curl -s -o /dev/null 127.0.0.1:19501/status && break; sleep 0.1; done; }
up 1
LG -rate ${RATE:-500} -dur ${DUR:-20}s -mix ${MIX:-put_small:8,put_med:2} -seed ${SEED:-31} -prefix k/ -putlog $RUN/puts.log > $RUN/load.json 2>$RUN/load.err &
LP=$!
sleep ${KILLAT:-10}
SP=$(pgrep -f "serve -addr 127.0.0.1:19500" | head -1); kill -9 $SP; echo "killed $SP at $(date -u +%T.%N)" > $RUN/kill.txt
while kill -0 $SP 2>/dev/null; do sleep 0.05; done
wait $LP
t0=$(date +%s.%N); up 2; t1=$(date +%s.%N); echo "reopen_s $(echo "$t1 - $t0" | bc)" >> $RUN/kill.txt
LG -mode verify -inflight -putlog $RUN/puts.log > $RUN/oracle.json 2>$RUN/oracle.err
pkill -TERM -f "serve -addr 127.0.0.1:19500"; for i in $(seq 1 600); do pgrep -f "serve -addr 127.0.0.1:19500" >/dev/null || break; sleep 0.1; done
$BIN verify -deep -store $SD/store > $RUN/verify.txt 2>&1; echo "verify_exit $?" >> $RUN/kill.txt
python3 -c "
import json;o=json.load(open('$RUN/oracle.json'));print('$NAME', 'oracle', o['pass'], 'acked', o['acked_puts'], 'unacked', o['failed_puts'], 'mismatch', o['content_mismatch'], 'get_err', o['get_errors'])"
cat $RUN/kill.txt; grep -i "result" $RUN/verify.txt | head -2
