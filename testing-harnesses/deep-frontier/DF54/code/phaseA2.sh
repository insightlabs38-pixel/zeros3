#!/bin/bash
# DF54 Phase A lifecycle lane: zeros3 online, rustfs (sequential). usage: phaseA2.sh WORK ZEROS3 RUSTFS CORPUS TAG
set -u
W=$1 Z=$2 RF=$3 C=$4 T=$5
D=$(dirname "$0")
mkdir -p "$W/runs"
python3 "$D/lifelane.py" zeros3 "$Z" "$C" "$W/lw" "$W/runs/life-$T.jsonl" --online > "$W/runs/life-$T-zeros3.out" 2>&1
rm -rf -- "$W/lw"
[ -n "$RF" ] && python3 "$D/lifelane.py" rustfs "$RF" "$C" "$W/lw" "$W/runs/life-$T.jsonl" > "$W/runs/life-$T-rustfs.out" 2>&1
rm -rf -- "$W/lw"
echo done > "$W/runs/life-$T.done"
