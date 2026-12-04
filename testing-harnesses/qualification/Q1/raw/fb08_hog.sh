#!/bin/bash
# usage: hog.sh LABEL BINARY SRC HOGS N -> N sequential runs while HOGS busy loops oversubscribe the 4 vCPU
L=$1; B=$2; SRC=$3; H=$4; N=$5; D=/tmp/claude-0/s/109497720961/scratchpad/q1/fb08/$L-hog$H; rm -rf $D; mkdir -p $D; cp $SRC $D/zeros3.go; cd $D
pids=(); for i in $(seq 1 $H); do (while :; do :; done) & pids+=($!); done
for i in $(seq 1 $N); do $B -test.run '^TestFB08NativeWireSelection$' -test.count=1 -test.v > run-$i.log 2>&1; done
kill ${pids[@]} 2>/dev/null; wait 2>/dev/null
f=$(grep -l -- '--- FAIL' run-*.log | wc -l)
echo -e "$L\t$H busy loops\t$f/$N FAIL\t$(grep -h 'did not improve\|inflated' run-*.log | sort | uniq -c | tr '\n' ' ')"
