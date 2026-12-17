#!/bin/bash
# usage: stress.sh LABEL BINARY  -> alone x10, then 4 concurrent loops x10; counts FAIL. Runs in a scratch cwd that
# holds the zeros3.go the binary was built from (the test reads ./zeros3.go as its text stimulus).
L=$1; B=$2; SRC=$3; D=/tmp/claude-0/s/109497720961/scratchpad/q1/fb08/$L; rm -rf $D; mkdir -p $D; cp $SRC $D/zeros3.go; cd $D
one() { $B -test.run '^TestFB08NativeWireSelection$' -test.count=1 -test.v > $1 2>&1; }
for i in $(seq 1 10); do one alone-$i.log; done
for j in 1 2 3 4; do (for i in $(seq 1 10); do one load-$j-$i.log; done) & done; wait
a=$(grep -l -- '--- FAIL' alone-*.log | wc -l); l=$(grep -l -- '--- FAIL' load-*.log | wc -l)
echo -e "$L\talone $a/10 FAIL\t4-way $l/40 FAIL\t$(grep -h 'did not improve\|inflated' alone-*.log load-*.log | sort | uniq -c | tr '\n' ' ')"
