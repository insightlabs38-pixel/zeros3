#!/bin/bash
# lane G: compressed-record GET, base vs combined (each arm builds its own store), A/A by repeating base.
B=$(dirname $0); IO=$B/../iobench/iobench; cd $B
for a in base comb; do
  rm -rf g-$a; $IO put -bin bin/$a-z3 -store g-$a -n 1500 -size 16384 -content text -conc 4 -manifest g-$a.json -out gput.jsonl -label put-$a >/dev/null 2>&1 || echo PUTFAIL $a
  bin/$a-z3 repack -apply -store g-$a > g-$a.repack 2>&1 || echo REPACKFAIL $a
  du -sb g-$a
done
for r in 1 2 3 4 5; do
  for arm in base:base comb:comb base:baseAA; do
    a=${arm%%:*}; lab=${arm#*:}
    $IO get -bin bin/$a-z3 -store g-$a -manifest g-$a.json -mode whole -conc 4 -reps 2 -out gget.jsonl -label "$lab-r$r" >/dev/null 2>&1 || echo GETFAIL $a
    /usr/bin/time -f "$lab r$r verify %e s %U u %S s" bin/$a-z3 verify -store g-$a -deep >/dev/null 2>>verify.txt
  done
done
echo DONE
