#!/bin/bash
# F28 calibration stability campaign: fresh-process repeats, CPU quotas, background load, memory limit.
# usage: run_calib.sh LABTEST OUTDIR SCRATCH   (root for cgroup v1 regimes; cgroups are created under f28*)
set -u
T=$1; O=$2; S=$3; mkdir -p "$O" "$S"
CG=/sys/fs/cgroup/cpu; MEMCG=$(awk -F: '$2~/(^|,)memory(,|$)/{print "/sys/fs/cgroup/memory"$3}' /proc/self/cgroup)
run() { # label budget [cpu-quota-us] [mem-bytes] [bg-procs]
  local L=$1 B=$2 Q=${3:-0} M=${4:-0} BG=${5:-0} pids=""
  for i in $(seq 1 $BG); do (while :; do :; done) & pids="$pids $!"; done
  local pre=""
  if [ "$Q" != 0 ]; then mkdir -p $CG/f28q$Q; echo 100000 > $CG/f28q$Q/cpu.cfs_period_us; echo $Q > $CG/f28q$Q/cpu.cfs_quota_us; pre="echo \$\$ > $CG/f28q$Q/cgroup.procs;"; fi
  if [ "$M" != 0 ]; then mkdir -p $MEMCG/f28m$M; echo $M > $MEMCG/f28m$M/memory.limit_in_bytes; pre="$pre echo \$\$ > $MEMCG/f28m$M/cgroup.procs;"; fi
  sh -c "$pre exec env F28_OUT=$O/$L.json F28_SCRATCH=$S F28_LABEL=$L F28_BUDGET=$B $T -test.run '^TestF28Calibrate\$' -test.count=1" > $O/$L.log 2>&1
  echo "$L exit=$? $(tail -2 $O/$L.log | head -1)"
  for p in $pids; do kill $p; done; wait $pids 2>/dev/null
}
for r in 1 2 3 4 5 6; do run aa-quick-$r quick; done
run full-1 full
run full-2 full
run quota150-quick quick 150000
run quota100-quick quick 100000
run quota50-quick quick 50000
run bg2-quick quick 0 0 2
run bg4-quick quick 0 0 4
run mem512-quick quick 0 536870912
for r in 7 8; do run aa-quick-$r quick; done
