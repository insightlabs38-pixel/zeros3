#!/usr/bin/env bash
set -euo pipefail
fixtures=$1
window=$2
work=$3
passes=$4
cores=$5
mkdir -p raw "$work"
export TMPDIR="$work" GOMAXPROCS=2
for ((i=1;i<=passes;i++)); do
    if (( i%2 )); then modes='stock refine'; wmodes='writerbase writer'; gmodes='stock target none'
    else modes='refine stock'; wmodes='writer writerbase'; gmodes='none target stock'; fi
    for f in text-wide binary-wide ladder-wide; do
        for p in $modes; do
            want=0; [[ "$p" != refine ]] || want=1
            MA59_EXPECT_HIT=$want MA59_FIXTURES="$fixtures" MA59_FAMILY=$f taskset -c "$cores" "$work/refine-$p.test" -test.run '^TestMA59RefineNative$' -test.v >"raw/refine-$p-$f-$i.txt"
        done
    done
    for p in $wmodes; do
        taskset -c "$cores" "$work/$p.test" -test.run '^TestMA59PlanWriterExact$' -test.v -test.bench '^BenchmarkMA59PlanWriter$' -test.benchmem -test.benchtime=220ms >"raw/writer-$p-$i.txt"
        MA59_FIXTURES="$fixtures" MA59_FAMILY=text-wide taskset -c "$cores" "$work/$p.test" -test.run '^TestMA59WriterGenerateNative$' -test.v >"raw/writer-native-$p-$i.txt"
    done
    for sz in 6 34; do for m in $gmodes;do
        MA59_WINDOW_READ="$window" MA59_WINDOW_TRIM=$m MA59_WINDOW_MIB=$sz MA59_WINDOW_BASES=2 \
        python3 code/peak-rss.py "raw/window-$m-$sz-$i.rss" taskset -c "$cores" \
        "$work/window.test" -test.run '^TestMA59Window$' -test.v >"raw/window-$m-$sz-$i.txt"
    done;done
done
