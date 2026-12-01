#!/bin/sh
# Interleaved multipart A/B on one binary: reuse (default) vs ZEROS3_INGEST_ABLATE=nopartreuse.
# usage: [OUT=DIR ROOT=FIXTURES SET=dev CPUS=0,1] mpab.sh TAG BIN REPS SHAPE:CLIENTS:PART...
tag=$1 bin=$2 reps=$3; shift 3
OUT=${OUT:-/tmp/df20/r}
cd "$(dirname "$0")/../../.."
for r in $(seq 1 $reps); do
  for spec in "$@"; do
    shape=${spec%%:*}; rest=${spec#*:}; c=${rest%%:*}; part=${rest#*:}
    order="reuse noreuse"; [ $((r % 2)) -eq 0 ] && order="noreuse reuse"
    for arm in $order; do
      abl=""; [ $arm = noreuse ] && abl=nopartreuse
      env ZEROS3_INGEST_ABLATE=$abl ZEROS3_DF20_ARM=$arm ZEROS3_DF20_ROOT=${ROOT:-/tmp/df20/h} ZEROS3_DF20_SET=${SET:-dev} ZEROS3_DF20_SHAPE=$shape ZEROS3_DF20_CLIENTS=$c ZEROS3_DF20_PART_MIB=$part \
        ZEROS3_DF20_OUT=$OUT/$tag.jsonl GOMAXPROCS=2 taskset -c ${CPUS:-0,1} python3 testing-harnesses/deep-frontier/DF20/run.py $OUT/$tag.receipts.jsonl $OUT/$tag-$arm-$shape-c$c-p$part-r$r.log -- $bin -test.run '^TestDF20Ingest$' -test.v -test.timeout 30m > /dev/null
    done
  done
done
echo finished >> $OUT/$tag.done
