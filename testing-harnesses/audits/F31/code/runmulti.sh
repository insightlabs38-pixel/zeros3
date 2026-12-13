#!/bin/bash
# F31 multi-store run: N serve processes (own fixture copies, own ports) share cgroup f31srv
# (cpuset 0-2); N loaders on cpu 3 each offer RATE/N. Env: NAME N RATE DUR BG SRVENV MIX SEED WARM.
set -u
F31=/home/user/f31; BIN=$F31/bin; RUN=$F31/runs/$NAME; CG=/sys/fs/cgroup
rm -rf $RUN; mkdir -p $RUN
echo -1 > $CG/cpu/f31srv/cpu.cfs_quota_us; echo -1 > $CG/memory/f31srv/memory.limit_in_bytes
for i in $(seq 1 $N); do cp -a $F31/fix/base $RUN/store$i; done
sync; echo 3 > /proc/sys/vm/drop_caches
case ${BG:-none} in none) MF="-maintenance off";; maint) MF="-maintenance all -maintenance-interval 0";; esac
P=()
for i in $(seq 1 $N); do
  sh -c "echo \$\$ > $CG/cpuset/f31srv/tasks; echo \$\$ > $CG/cpu/f31srv/tasks; echo \$\$ > $CG/memory/f31srv/tasks; exec env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY F31_LAB_OUT=$RUN/srv$i.jsonl F31_LAB_CTL=127.0.0.1:$((19500+2*i+1)) ${SRVENV:-} $BIN/zeros3lab serve -addr 127.0.0.1:$((19500+2*i)) -access-key AKIAZEROS3EXAMPLE01 -secret-key zeros3exampleSecretKeyForM1TestingOnly01 -store $RUN/store$i $MF" > $RUN/srv$i.log 2>&1 &
  P+=($!)
done
for i in $(seq 1 $N); do for k in $(seq 1 300); do curl -s -o /dev/null 127.0.0.1:$((19500+2*i+1))/status && break; sleep 0.1; done; done
R=$(python3 -c "print($RATE/$N)")
# 5 s warm-up per store, discarded (as in run1.sh)
W=()
for i in $(seq 1 $N); do
  sh -c "echo \$\$ > $CG/cpuset/f31cli/tasks; exec $BIN/f31load -endpoint http://127.0.0.1:$((19500+2*i)) -rate $R -dur ${WARM:-5}s -mix $MIX -seed 999 -prefix warm/" > $RUN/warm$i.json 2>$RUN/warm$i.err &
  W+=($!)
done
wait ${W[@]}
KP=()
if [ "${BG:-none}" = maint ]; then for i in $(seq 1 $N); do (while kill -0 ${P[$((i-1))]} 2>/dev/null; do curl -s 127.0.0.1:$((19500+2*i+1))/maint >/dev/null; sleep 1; done) & KP+=($!); done; fi
for i in $(seq 1 $N); do curl -s "127.0.0.1:$((19500+2*i+1))/mark?m=load_start" >/dev/null; done
L=()
for i in $(seq 1 $N); do
  sh -c "echo \$\$ > $CG/cpuset/f31cli/tasks; exec $BIN/f31load -endpoint http://127.0.0.1:$((19500+2*i)) -rate $R -dur ${DUR}s -mix $MIX -seed $((SEED*10+i)) -prefix r/ -out $RUN/req$i.csv" > $RUN/load$i.json 2>$RUN/load$i.err &
  L+=($!)
done
wait ${L[@]}
for i in $(seq 1 $N); do curl -s "127.0.0.1:$((19500+2*i+1))/mark?m=load_end" >/dev/null; done
sleep 0.3
[ ${#KP[@]} -gt 0 ] && kill ${KP[@]} 2>/dev/null
kill -TERM ${P[@]}; wait ${P[@]} 2>/dev/null
rm -rf $RUN/store*
