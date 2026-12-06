#!/usr/bin/env bash
set -eu
p=$1
export GOMAXPROCS=1
for r in $(seq 0 7); do
    if ((r%2==0)); then modes='base selected'; else modes='selected base'; fi
    for m in $modes; do taskset -c 8 "$p/$m.test" -test.run '^$' \
        -test.bench '^BenchmarkMA124/(DEFLATE|LZRC)/(5|33)/(4096|65536)/(warm|cold|no-window)$' \
        -test.benchtime=180x -test.count=1 >> "$p/logs/final-$m.log"; done
done
