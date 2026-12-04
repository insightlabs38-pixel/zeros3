#!/usr/bin/env bash
set -euo pipefail
native=$(realpath "$1")
part="$2"; v="$3"
for i in 1 2 3 4 5; do
 for arm in $([[ $((i%2)) == 1 ]] && echo "stock $v" || echo "$v stock"); do
  bash code/run.sh "$native" sample "$part" git 0 "time-$part-$i" "$arm"
 done
done
python3 code/summarize.py timing > raw/timing.tsv
