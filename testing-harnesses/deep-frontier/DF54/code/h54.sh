#!/bin/bash
# DF54 frozen holdout driver (FROZEN.md). usage: h54.sh WORK CORPUS BASE_BIN CAND_BIN OUTDIR
# Runs the 14-epoch online lifecycle lane, arms interleaved base cand cand base, one at a time.
set -u
W=$1 C=$2 B=$3 K=$4 O=$5
D=$(dirname "$(readlink -f "$0")")
mkdir -p "$O"
i=0
for arm in base cand cand base; do
  i=$((i+1)); bin=$B; [ $arm = cand ] && bin=$K
  DF54_TGZ_PREFIX=wire-plotly python3 -I "$D/lifelane.py" zeros3 "$bin" "$C" "$W/h54w" "$O/h54-$i-$arm.jsonl" --online > "$O/h54-$i-$arm.out" 2>&1
  cp "$W/h54w/server.log" "$O/h54-$i-$arm.server.log" 2>/dev/null
  rm -rf -- "$W/h54w"
done
echo DONE > "$O/DONE"
