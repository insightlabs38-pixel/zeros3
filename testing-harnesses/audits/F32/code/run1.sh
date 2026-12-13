#!/bin/bash
# run1.sh FAMILY POLICY [STAGES] [TAG]: one lab run on a fresh store; output stage/raw/runs/<fam>.<pol>.<tag>.txt
# env: BIN (default bin/f32lab.test), DATA (default /home/user/f32/data)
set -u
fam=$1; pol=$2; stages=${3:-ogs}; tag=${4:-r1}
BIN=${BIN:-/home/user/f32/bin/f32lab.test}; DATA=${DATA:-/home/user/f32/data}
out=/home/user/f32/stage/raw/runs/$fam.$pol.$tag.txt; mkdir -p $(dirname $out)
work=/home/user/f32/scratch/$fam.$pol.$tag; rm -rf "$work"; mkdir -p "$work"
cd /home/user/f32/lab
{ echo "F32RUN fam=$fam pol=$pol stages=$stages tag=$tag bin=$(sha256sum $BIN|cut -c1-12) start=$(date -u +%FT%TZ)"
  F32_MANIFEST=$DATA/$fam.tsv F32_POLICY=$pol F32_STAGES=$stages F32_KEEP=$work/store ZEROS3_CHUNK_CACHE_MIB=${CACHE:-32} \
  /home/user/f32/bin/ptime $BIN -test.run '^TestF32Lab$' -test.v -test.timeout 3h 2>&1 | grep -E '^(F32|---|FAIL|PASS|ok|panic|\s+zeros3)' 
  echo "F32END $(date -u +%FT%TZ)"; } > $out 2>&1
rm -rf "$work"
grep -E 'F32SNAP|F32READ|F32TIME|F32OUT|FAIL|panic' $out | head -20
