#!/usr/bin/env bash
set -euo pipefail
raw=$1
export MA33_FIXTURES=$2 GOMAXPROCS=2
cpu=$(awk '/Cpus_allowed_list/ {split($2,a,/[,-]/); print a[1]}' /proc/self/status)
for v in stock lut seed slot header link unitwire lut+slot+header;do
  label=${v//+/-}; [[ "$v" != lut+slot+header ]] || label=all
  x="variants/$v/a.test"; test -x "$x"
  "$x" -test.run '^TestMA34' -test.v >"$raw/exact-$label.log" 2>&1
  grep -E 'MA34(NATIVE|LENGTHS)' "$raw/exact-$label.log" | sed -E 's/^.*MA34(NATIVE|LENGTHS) /MA34\1 /' >"$raw/parity-$label.tsv"
  [[ "$v" == stock ]] || cmp "$raw/parity-$label.tsv" "$raw/parity-stock.tsv"
done
for i in 1 2 3 4; do
  if ((i%2)); then arms=(stock lut seed slot header link unitwire lut+slot+header)
  else arms=(lut+slot+header unitwire link header slot seed lut stock);fi
  for v in "${arms[@]}";do
    label=${v//+/-}; [[ "$v" != lut+slot+header ]] || label=all
    x="variants/$v/a.test"
    taskset -c "$cpu" "$x" -test.run '^$' -test.bench '^BenchmarkMA34(WindowState|HeaderMeta|Native)$' -test.cpu 1 -test.benchmem -test.benchtime=105ms >"$raw/screen-$label-$i.log" 2>&1
  done
done
