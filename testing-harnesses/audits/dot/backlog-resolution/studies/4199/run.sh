#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
for n in 16384 65536 262144;do python studies/4198/model.py "$base/zs-fastq4141" "$base/zs-fastq4144" "$n" > "studies/4199/out/page-$n.json";done
python studies/4199/pair.py "$base/zs-fastq4141" > studies/4199/out/pair.json
python studies/4199/summarize.py > studies/4199/out/summary.json
