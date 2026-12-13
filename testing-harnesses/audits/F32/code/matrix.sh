#!/bin/bash
# matrix.sh TAG STAGES POLICIES FAMILIES...: serial lab runs (one at a time so latency is not shared)
tag=$1; stages=$2; pols=$3; shift 3
for f in "$@"; do for p in $pols; do
  echo "$(date -u +%T) $f $p $stages" >> /home/user/f32/stage/raw/runs/matrix.$tag.log
  /home/user/f32/stage/code/run1.sh $f $p $stages $tag > /dev/null 2>&1
done; done
echo "$(date -u +%T) done" >> /home/user/f32/stage/raw/runs/matrix.$tag.log
