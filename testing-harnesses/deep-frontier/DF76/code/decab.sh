#!/bin/bash
# decab.sh reps arm... : interleaved decode A/B, best-of-rounds MB/s per file
cd $(dirname $0); reps=$1; shift
for r in $(seq $reps); do for a in "$@"; do
DF76_IN=${FILES:-$(ls corpus/dev/{bin,bin2,json,logs,ndjson,src} | paste -sd,)} DF76_ARMS=${ARMS:-nodict} DF76_DEC=${ROUNDS:-15} ./$a.test -test.run TestDF76Kernel | grep DF76DEC | awk -v a=$a -v r=$r '{print a, r, $2"/"$3, $10, $11}'
done; done
