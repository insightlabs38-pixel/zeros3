#!/usr/bin/env bash
# Usage: run_139.sh TEST_DIRECTORY /path/to/sqlite3.c
# TEST_DIRECTORY contains base.test, logical.test, recycle.test, both.test.
set -euo pipefail
dir=$1
export ZS_MA139_ASSET=$2 GOMAXPROCS=2
for round in 1 2 3 4 5 6; do
 if ((round%2==0)); then order='both recycle logical base'; else order='base logical recycle both'; fi
 for shape in compressed raw mix small authentic; do
  for profile in 0 1; do
   for variant in $order; do
    printf 'VARIANT139 %s %s\n' "$round" "$variant"
    ZS_MA139_SHAPE=$shape ZS_MA139_HEAP=$profile "$dir/$variant.test" -test.run '^TestMA139Evidence$' -test.timeout 25s
   done
  done
 done
done
