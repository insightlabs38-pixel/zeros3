#!/usr/bin/env bash
set -eu
p=$1
shift
export GOMAXPROCS=3
for m in "$@"; do test -x "$p/$m.test"; done
for round in $(seq 1 5); do
    modes=("$@")
    if ((round%2==0)); then
        modes=()
        for x in "$@"; do modes=("$x" "${modes[@]}"); done
    fi
    for m in "${modes[@]}"; do
        taskset -c 6-8 "$p/$m.test" -test.run '^$' -test.bench '^BenchmarkMA125' \
           -test.benchtime=8x -test.count=1 >> "$p/logs/bench-$m.log"
    done
done
