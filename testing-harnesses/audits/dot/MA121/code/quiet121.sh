#!/usr/bin/env bash
set -euo pipefail
p="$d/ma121/tmp"; source "$p/code/inputs121.sh"
export MA116_INPUTS="$MA121_BENCH:$new/FSharp.Core-10.0.100.dll:$new/FSharp.Core-8.0.403.dll" GOMAXPROCS=1 GOGC=100
for _ in $(seq 1 360); do [ -s "$p/logs/whole-cpu.tsv" ] && break; sleep 1; done
test -s "$p/logs/whole-cpu.tsv"
n="$p/quiet"; mkdir -p "$n"
lane=(base count_scratch count_scratch base base count_scratch count_scratch base)
for k in "${!lane[@]}"; do
 m=${lane[$k]}
 taskset -c 8 "$p/$m.test" -test.run '^$' -test.bench '^BenchmarkMA121Stages/.+/(combined|collect)$' -test.benchtime=100ms -test.benchmem > "$n/bench-$k-$m.log"
 grep -q '^PASS$' "$n/bench-$k-$m.log"
done
python "$p/code/bench-summary121.py" "$n" > "$p/logs/quiet.tsv"
