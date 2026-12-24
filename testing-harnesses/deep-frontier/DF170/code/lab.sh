#!/bin/sh
# lab.sh PIN_TEST_BINARY NEW_TEST_BINARY ROUNDS > out.jsonl; the DF170* variables of lab_test.go.txt choose the input.
# Interleaved, the order rotating by round, with a second pin run per round (A/A).
for r in $(seq $3); do
  case $((r % 3)) in 0) o="pin new pin2" ;; 1) o="new pin pin2" ;; 2) o="pin pin2 new" ;; esac
  for w in $o; do
    b=$1; [ $w = new ] && b=$2
    $b -test.run '^TestDF170Lab$' -test.timeout 10m | sed -n -e "s/^{/{\"in\":\"$DF170NAME\",\"who\":\"$w\",\"round\":$r,/p" -e '/^\(---\|FAIL\|panic\)/p'
  done
done
