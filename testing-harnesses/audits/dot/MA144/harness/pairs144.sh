#!/usr/bin/env bash
set -euo pipefail
p=$1; mask=$2; pick=$3
for i in 1 2 3 4 5 6; do
 if [ $((i % 2)) -eq 1 ]; then
  order=(base "$pick" input)
 else
  order=(input "$pick" base)
 fi
 if [ "$pick" = input ]; then
  if [ $((i % 2)) -eq 1 ]; then order=(base input); else order=(input base); fi
 fi
 for v in "${order[@]}"; do
  printf 'PAIR\t%d\t%s\n' "$i" "$v" >> "$p/logs/matched-$v.log"
  taskset -c "$mask" "$p/$v.test" -test.v -test.run '^TestMA144ProofGrid/(raw-4096|raw-65536|deflate-65536|blocked-65536)$' >> "$p/logs/matched-$v.log" 2>&1
 done
done
