#!/bin/sh
# The held-out run of raw/frozen.md. usage: hold.sh LAB_BINARY DATA_DIR WORK_DIR OUT.jsonl GROUP ROUND...
lab=$1 data=$2 work=$3 out=$4 group=$5; shift 5
run() { env LABDIR="$work" ROUND=$r "$@" "$lab" -test.run 'TestDF150Lab$' -test.v 2>&1 | sed -n "s/^LAB {/LAB {\"round\":$r,/p;/FAIL\|lab_test/p" >> "$out"; }
# each line: the arms of one comparison, rotated by the round
rot() { n=$#; k=$((r % n)); while [ $k -gt 0 ]; do x=$1; shift; set -- "$@" "$x"; k=$((k-1)); done; echo "$@"; }
for r in "$@"; do case $group in
series) for d in django numpy; do for a in $(rot tree:A tree:B objects:- host:-); do run LAB=series DATA="$data/$d" ARM=${a%:*} TAG="$d ${a#*:}" ALL=$([ $r = 1 ] && echo 1); done; done ;;
file) for p in random db; do for a in $(rot tree:A tree:B tree:bookend volume:- host:-); do m=1 t=4; [ ${a#*:} = bookend ] && m=0 t=0
        run LAB=file PATTERN=$p SEED=91 SIZE=83886080 COMMITS=300 BATCH=8 IO=8192 ARM=${a%:*} TAG="$p ${a#*:}" MERGE=$m TORN=$t; done; done
      for a in $(rot tree:A tree:B tree:bookend volume:- host:-); do m=1 t=4; [ ${a#*:} = bookend ] && m=0 t=0
        run LAB=file PATTERN=log SEED=91 SIZE=6291456 BATCH=4 IO=1000 ARM=${a%:*} TAG="log ${a#*:}" MERGE=$m TORN=$t; done ;;
meta) for a in $(rot tree:A tree:B objects:- host:-); do run LAB=meta SEED=91 DIRS=300 FILES=70 ARM=${a%:*} TAG="meta ${a#*:}"; done
      for n in 2000 50000 400000; do run LAB=scale SEED=91 N=$n ARM=tree TAG="scale $n"; done ;;
trace) for m in delete wal; do for a in $(rot tree:A tree:B host:-); do run LAB=trace DATA="$data/hold-$m.jsonl" ARM=${a%:*} TAG="$m ${a#*:}"; done; done ;;
esac; done
