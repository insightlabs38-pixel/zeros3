#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-pysam4097-vendor"
if ! python -c 'import pysam;assert pysam.__version__=="0.24.1"' >/dev/null;then mkdir -p "$base/zs-pysam4097-vendor";python -m pip install --disable-pip-version-check --no-deps --target "$base/zs-pysam4097-vendor" pysam==0.24.1;fi
d="$base/zs-tabix4097";mkdir -p "$d"
if ! test -f "$d/dm6.ncbiRefSeq.gtf.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/dm6/bigZips/genes/dm6.ncbiRefSeq.gtf.gz -o "$d/dm6.ncbiRefSeq.gtf.gz";fi
echo "a1a91750fed158c1273c1a012fb0aa6ab72b20a864f97b8bf7c02b79860499fa  $d/dm6.ncbiRefSeq.gtf.gz"|sha256sum -c - >&2
w=$(mktemp -d "$base/zs-native-stage-tmp/tabix4103.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4103/experiment.py "$w/input" "$d/dm6.ncbiRefSeq.gtf.gz"
