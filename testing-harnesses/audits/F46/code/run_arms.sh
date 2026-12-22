#!/bin/bash
# Run arms on workloads, one process per run, arm order rotated per round.
# usage: run_arms.sh OUT.jsonl ROUNDS "WL1 WL2 ..." "ARM1 ARM2 ..."   (ZeroS3 arms need $LABBIN, built with
#   go test -c -tags f46lab -o $LABBIN in a tree with zeros3_f46lab_test.go; external arms: qcow2*, rawcp)
set -u
out=$1; rounds=$2; wls=$3; arms=($4)
code=$(cd "$(dirname "$0")" && pwd)
for ((r=0; r<rounds; r++)); do
  for wl in $wls; do
    n=${#arms[@]}
    for ((i=0; i<n; i++)); do
      arm=${arms[$(( (i + r) % n ))]}
      echo "$(date -u +%H:%M:%S) round $r $(basename $wl) $arm"
      case $arm in
        qcow2*|rawcp) python3 -I "$code/ext_arms.py" "$wl" "$arm" /home/user/scratch-ext "$out" > /dev/null || echo "FAILED $arm $wl" ;;
        *) F46_WL=$wl F46_ARM=$arm F46_OUT=$out F46_SCRATCH=/home/user/scratch "$LABBIN" -test.run TestF46Lab -test.count=1 -test.timeout 0 > /tmp/f46run.log 2>&1 || { echo "FAILED $arm $wl"; tail -5 /tmp/f46run.log; } ;;
      esac
    done
  done
done
