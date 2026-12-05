#!/usr/bin/env bash
set -euo pipefail
raw=$1; export MA34_HOLDOUT=$2 GOMAXPROCS=2
cpu=$(awk '/Cpus_allowed_list/ {split($2,a,/[,-]/);print a[1]}' /proc/self/status)
for v in stock slot slot+unitwire;do
  label=${v//+/-}
  b="variants/$v/confirm.test"
  "$b" -test.run '^TestMA34(HeldTape|Footprint)$' -test.v >"$raw/held-exact-$label.log" 2>&1
  grep 'MA34HELD' "$raw/held-exact-$label.log" | sed -E 's/^.*MA34HELD /MA34HELD /' >"$raw/held-parity-$label.tsv"
  [[ "$v" == stock ]] || cmp "$raw/held-parity-$label.tsv" "$raw/held-parity-stock.tsv"
done
for i in 1 2 3 4;do
  if ((i%2)); then arms=(stock slot slot+unitwire);else arms=(slot+unitwire slot stock);fi
  for v in "${arms[@]}";do
    label=${v//+/-}
    b="variants/$v/confirm.test"
    taskset -c "$cpu" "$b" -test.run '^$' -test.bench '^BenchmarkMA34HeldEncode$' -test.cpu 1 -test.benchmem -test.benchtime=170ms >"$raw/held-encode-$label-$i.log" 2>&1
    if ((i<=3));then
      taskset -c "$cpu" "$b" -test.run '^$' -test.bench '^BenchmarkMA34HeldReplay$' -test.cpu 1 -test.benchmem -test.benchtime=170ms >"$raw/held-replay-$label-$i.log" 2>&1
    fi
  done
done
