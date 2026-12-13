#!/bin/bash
# F31 single run: fresh copy of a fixture store, server in the f31srv cgroups
# (cpuset 0-2, optional CFS quota and memory limit), open-loop load from cpu 3.
# Env: NAME FIX BG(none|maint|opt|verify|verifydeep) QUOTA(cpus, empty=none) MEM(MiB, empty=none)
#      GOMEMLIM(MiB) RATE DUR MIX BURST SEED WARM EXTRA(server flags) PREFIX SRVENV
set -u
F31=/home/user/f31; BIN=$F31/bin; RUN=$F31/runs/$NAME
rm -rf $RUN; mkdir -p $RUN
cp -a $FIX $RUN/store
sync; echo 3 > /proc/sys/vm/drop_caches
CG=/sys/fs/cgroup
if [ -n "${QUOTA:-}" ]; then echo $(python3 -c "print(int(${QUOTA}*100000))") > $CG/cpu/f31srv/cpu.cfs_quota_us; else echo -1 > $CG/cpu/f31srv/cpu.cfs_quota_us; fi
if [ -n "${MEM:-}" ]; then echo $((MEM<<20)) > $CG/memory/f31srv/memory.limit_in_bytes; else echo -1 > $CG/memory/f31srv/memory.limit_in_bytes; fi
echo 0 > $CG/memory/f31srv/memory.max_usage_in_bytes 2>/dev/null
case ${BG:-none} in
  none) MF="-maintenance off";;
  maint) MF="-maintenance all -maintenance-interval 0";;
  opt) MF="-maintenance optimize -maintenance-interval 0 -optimize-settle 2s -optimize-max-delay 10s";;
  verify|verifydeep) MF="-maintenance off";;
esac
GML=""; [ -n "${GOMEMLIM:-}" ] && GML="GOMEMLIMIT=${GOMEMLIM}MiB"
sh -c "echo \$\$ > $CG/cpuset/f31srv/tasks; echo \$\$ > $CG/cpu/f31srv/tasks; echo \$\$ > $CG/memory/f31srv/tasks; exec env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY -u AWS_SESSION_TOKEN F31_LAB_OUT=$RUN/srv.jsonl F31_LAB_CTL=127.0.0.1:19401 $GML ${SRVENV:-} $BIN/${ZBIN:-zeros3lab} serve -addr 127.0.0.1:19400 -access-key AKIAZEROS3EXAMPLE01 -secret-key zeros3exampleSecretKeyForM1TestingOnly01 -store $RUN/store $MF ${EXTRA:-}" > $RUN/srv.log 2>&1 &
SPID=$!
for i in $(seq 1 300); do curl -s -o /dev/null 127.0.0.1:19401/status && break; sleep 0.1; done
LG() { sh -c "echo \$\$ > $CG/cpuset/f31cli/tasks; exec $BIN/f31load $*"; }
# warm-up (discarded): same mix at the run rate
LG -rate ${RATE} -dur ${WARM:-10}s -mix ${MIX} -seed 999 -prefix warm/ > $RUN/warm.json 2>$RUN/warm.err
curl -s "127.0.0.1:19401/mark?m=bg_start" >/dev/null
case ${BG:-none} in
  maint) (while kill -0 $SPID 2>/dev/null; do curl -s 127.0.0.1:19401/maint >/dev/null; sleep 1; done) & KP=$!;;
  opt) (while kill -0 $SPID 2>/dev/null; do curl -s 127.0.0.1:19401/maint >/dev/null; sleep 2; done) & KP=$!;;
  verify) curl -s "127.0.0.1:19401/verify?deep=0&loop=0" >/dev/null; KP=;;
  verifydeep) curl -s "127.0.0.1:19401/verify?deep=1&loop=0" >/dev/null; KP=;;
  *) KP=;;
esac
curl -s "127.0.0.1:19401/mark?m=load_start" >/dev/null
[ -n "${HEAP:-}" ] && (for h in $HEAP; do sleep $h; curl -s -o $RUN/heap_$h.pprof "127.0.0.1:19401/debug/pprof/heap"; done) &
[ -n "${PPROF:-}" ] && (sleep 5; curl -s -o $RUN/cpu.pprof "127.0.0.1:19401/debug/pprof/profile?seconds=${PPROF}") &
BA=""; [ -n "${BURST:-}" ] && BA="-burst ${BURST}"
LG -rate ${RATE} -dur ${DUR}s -mix ${MIX} -seed ${SEED:-1} -prefix ${PREFIX:-r/} $BA ${LGX:-} -out $RUN/req.csv > $RUN/load.json 2>$RUN/load.err
curl -s "127.0.0.1:19401/mark?m=load_end" >/dev/null
curl -s 127.0.0.1:19401/status > $RUN/status_end.json
curl -s 127.0.0.1:19401/stopbg >/dev/null
[ -n "$KP" ] && kill $KP 2>/dev/null
cat $CG/memory/f31srv/memory.max_usage_in_bytes > $RUN/cg_mem_max 2>/dev/null
cat $CG/memory/f31srv/memory.failcnt > $RUN/cg_mem_failcnt 2>/dev/null
kill -TERM $SPID; wait $SPID 2>/dev/null
du -sb $RUN/store | cut -f1 > $RUN/store_bytes_end
rm -rf $RUN/store
cat $RUN/load.json
