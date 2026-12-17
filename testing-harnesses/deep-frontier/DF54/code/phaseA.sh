#!/bin/bash
# DF54 Phase A: DF28 signed-S3 lane on the current engine plus RustFS and restic controls (sequential).
# usage: phaseA.sh WORKDIR ZEROS3_BIN RUSTFS_BIN RESTIC_BIN CORPUS
set -u
W=$1 Z=$2 RF=$3 RS=$4 C=$5
L=$(dirname "$0")/../../DF28
mkdir -p "$W/runs"
python3 "$L/s3lane.py" zeros3 "$Z" "$C" "$W/s3w" "$W/runs/s3-zeros3.jsonl" --maint > "$W/runs/s3-zeros3.out" 2>&1
python3 "$L/s3lane.py" rustfs "$RF" "$C" "$W/s3r" "$W/runs/s3-rustfs.jsonl" > "$W/runs/s3-rustfs.out" 2>&1
rm -rf -- "$W/s3r"
"$L/restic_lane.sh" "$RS" "$C" "$W/rw" > "$W/runs/restic.jsonl" 2>&1
rm -rf -- "$W/rw/tree" "$W/rw/restore"
echo done > "$W/runs/phaseA.done"
