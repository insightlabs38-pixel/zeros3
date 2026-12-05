#!/usr/bin/env bash
# Run from the LR23 experiment folder after building exact named-file binaries.
set -euo pipefail
raw=$1
export LR23_HOLDOUT=$2 GOMAXPROCS=1
cpu=$(awk '/Cpus_allowed_list/ {split($2,a,/[,-]/);print a[1]}' /proc/self/status)
for v in stock prefix inline; do
    "variants/$v/confirm.test" -test.run '^TestLR23HoldoutTape$' -test.v >"$raw/hold-exact-$v.log" 2>&1
    grep 'LR23HOLD' "$raw/hold-exact-$v.log" | sed -E 's/^.*LR23HOLD /LR23HOLD /' >"$raw/hold-identity-$v.tsv"
    [[ "$v" == stock ]] || cmp "$raw/hold-identity-stock.tsv" "$raw/hold-identity-$v.tsv"
done
for i in 1 2 3 4 5; do
    case $i in
        1|4) order=(stock prefix inline);;
        2|5) order=(inline prefix stock);;
        3) order=(prefix stock inline);;
    esac
    for v in "${order[@]}"; do
        x="variants/$v/confirm.test"
        taskset -c "$cpu" "$x" -test.run '^$' -test.bench '^BenchmarkLR23HoldoutEncode$' -test.benchmem -test.cpu 1 -test.benchtime=175ms >"$raw/hold-encode-$v-$i.log" 2>&1
        if ((i<=3)); then
            taskset -c "$cpu" "$x" -test.run '^$' -test.bench '^BenchmarkLR23HoldoutReplay$' -test.benchmem -test.cpu 1 -test.benchtime=175ms >"$raw/hold-replay-$v-$i.log" 2>&1
        fi
    done
done
