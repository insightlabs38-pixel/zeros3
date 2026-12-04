#!/usr/bin/env bash
set -euo pipefail
base=$1; combined=$2; out=$3
mkdir -p "$out"
export GOMAXPROCS=4
for i in {1..5}; do
 vs=(base combined)
 if ((i%2==0));then vs=(combined base);fi
 for v in "${vs[@]}"; do
  printf 'pair=%s version=%s\n' "$i" "$v"
  "${!v}" -test.timeout=2m -test.v -test.run '^TestMA12SignedTiming$'
 done
done > "$out/signed-paired.log"
