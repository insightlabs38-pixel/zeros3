#!/bin/bash
# Held-out lifecycle A/B: rotated rounds of pin, cand and pin again (A/A) per (pair, RTT).
out=/home/user/df121/raw
life() { # arm rtt label env...
  local arm=$1 rtt=$2 label=$3; shift 3
  ( cd /tmp && env F41_RTT_MS=$rtt "$@" /home/user/df121/bin/$arm.test -test.count=1 -test.run 'TestF41LabLifecycle$' -test.v 2>&1 ) |
    grep '^F41 phase=' | sed "s/^F41 /$label /"
}
run() { # pair rtt file env...
  local pair=$1 rtt=$2 f=$3; shift 3
  local r=0
  for order in "pin cand pinAA" "cand pinAA pin" "pinAA pin cand"; do
    r=$((r+1))
    for arm in $order; do
      a=$arm; [ $arm = pinAA ] && a=pin
      life $a $rtt "arm=$arm pair=$pair round=$r" "$@" >> $f
    done
  done
}
date -u +"start %FT%TZ" > $out/ab-runlog.txt
run HO-A 0 $out/ho-A-0ms.txt F41_TREE=/usr/lib/python3.11 F41_TREE2=/usr/lib/python3.12
run HO-B 0 $out/ho-B-0ms.txt F41_TREE=/usr/lib/python3.12 F41_TREE2=/usr/lib/python3.13
run HO-A 5 $out/ho-A-5ms.txt F41_TREE=/usr/lib/python3.11 F41_TREE2=/usr/lib/python3.12
run HO-B 5 $out/ho-B-5ms.txt F41_TREE=/usr/lib/python3.12 F41_TREE2=/usr/lib/python3.13
run HO-A 20 $out/ho-A-20ms.txt F41_TREE=/usr/lib/python3.11 F41_TREE2=/usr/lib/python3.12 F41_MAXFILES=600
date -u +"end %FT%TZ" >> $out/ab-runlog.txt
