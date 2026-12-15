#!/bin/bash
# Held-out runs per SPEC.md: three rotated rounds per (pair, RTT).
out=/home/user/f41/pub/testing-harnesses/audits/F41/raw
L=/home/user/f41/bin/life.sh
run() { # pair rtt file extra-env...
  local pair=$1 rtt=$2 f=$3; shift 3
  for order in "pin cand pinAA" "cand pinAA pin" "pinAA pin cand"; do
    r=$((r+1))
    for arm in $order; do
      a=$arm; [ $arm = pinAA ] && a=pin
      $L $a $rtt "$pair round=$r" "$@" | sed "s/^arm=pin /arm=$arm /" >> $f
    done
  done
}
date -u +"start %FT%TZ" > $out/ho-runlog.txt
r=0; run HO-A 0 $out/ho-A-0ms.txt F41_TREE=/usr/lib/python3.11 F41_TREE2=/usr/lib/python3.12
r=0; run HO-A 5 $out/ho-A-5ms.txt F41_TREE=/usr/lib/python3.11 F41_TREE2=/usr/lib/python3.12
r=0; run HO-B 5 $out/ho-B-5ms.txt F41_TREE=/usr/lib/python3.12 F41_TREE2=/usr/lib/python3.13
r=0; run HO-A 20 $out/ho-A-20ms.txt F41_TREE=/usr/lib/python3.11 F41_TREE2=/usr/lib/python3.12 F41_MAXFILES=600
date -u +"end %FT%TZ" >> $out/ho-runlog.txt
