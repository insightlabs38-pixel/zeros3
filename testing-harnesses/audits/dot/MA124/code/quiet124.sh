#!/usr/bin/env bash
set -eu
p=$1
export GOMAXPROCS=1
for m in base all merged views; do test -x "$p/$m.test"; done
for round in $(seq 0 7); do
    case $((round%4)) in
       0) modes='base merged all views';;
       1) modes='merged views base all';;
       2) modes='all base views merged';;
       3) modes='views all merged base';;
    esac
    for m in $modes; do
        taskset -c "${MA124_CPU:-8}" "$p/$m.test" -test.run '^$' \
           -test.bench '^BenchmarkMA124/(DEFLATE|LZRC)/(5|33)/(4096|65536)/warm$' \
           -test.benchtime=300x -test.count=1 >> "$p/logs/quiet-$m.log"
    done
done
