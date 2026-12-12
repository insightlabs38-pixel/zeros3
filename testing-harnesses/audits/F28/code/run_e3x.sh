#!/bin/bash
# E3 (and the post-hold exploratory pacing check, via F28_E3_PLANS and F28_E3_QUOTAS): maintenance workers under open-loop foreground load, three CPU regimes (cgroup v1 cfs quota).
# usage: run_e3.sh LABTEST CALIB_DIR OUTDIR SCRATCH SET SEED REPS
set -u
T=$1; CD=$2; O=$3; S=$4; SET=$5; SEED=$6; REPS=$7; CG=/sys/fs/cgroup/cpu
P=${F28_E3_PLANS:-none,w1d0,w2d0,w4d0,w8d0,w2d50,auto}; QS=${F28_E3_QUOTAS:-0 200000 100000}
for Q in $QS; do
  pre=""; CAL=$CD/full-1.json
  if [ $Q != 0 ]; then mkdir -p $CG/f28e3q$Q; echo 100000 > $CG/f28e3q$Q/cpu.cfs_period_us; echo $Q > $CG/f28e3q$Q/cpu.cfs_quota_us; pre="echo \$\$ > $CG/f28e3q$Q/cgroup.procs;"; fi
  [ $Q = 200000 ] && CAL=$CD/quota200-full.json
  [ $Q = 100000 ] && CAL=$CD/quota100-quick.json
  [ -f $CAL ] || CAL=$CD/full-1.json
  sh -c "$pre cd /home/user/f28/lab && exec env F28_ROWS=$O/$SET.jsonl F28_SET=$SET F28_SEED=$SEED F28_REPS=$REPS F28_UNITS=16 F28_PLANS=$P F28_CALIB=$CAL F28_SCRATCH=$S F28_QUOTA_LABEL=$Q $T -test.run '^TestF28FgBg\$' -test.v -test.timeout 120m" > $O/$SET-q$Q.log 2>&1
  echo "$SET q$Q exit=$? $(grep -c 'rep[0-9]:' $O/$SET-q$Q.log) rows"
done
