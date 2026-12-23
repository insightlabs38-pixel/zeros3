#!/bin/sh
# lab.sh PIN_TEST_BINARY NEW_TEST_BINARY ROUNDS MODES > out.jsonl
# Interleaved, the order rotating by round, with a second pin run per round (A/A).
for r in $(seq $3); do
  case $((r % 3)) in 0) o="pin new pin2" ;; 1) o="new pin pin2" ;; 2) o="pin pin2 new" ;; esac
  for m in $4; do
    for w in $o; do
      b=$1; [ $w = new ] && b=$2
      DF145LAB=$m $b -test.run '^TestDF145Lab$' -test.timeout 10m | sed -n "s/^{/{\"who\":\"$w\",\"round\":$r,/p"
    done
  done
done
