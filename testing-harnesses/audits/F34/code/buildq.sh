#!/bin/bash
# buildq.sh TAG STAGES "POLICIES" FAMILIES...: serial store builds
tag=$1; stages=$2; pols=$3; shift 3
L=/home/user/f34/stage/raw/builds/queue.$tag.log; mkdir -p $(dirname $L)
for f in "$@"; do for p in $pols; do
  echo "$(date -u +%T) $f $p" >> $L
  /home/user/f34/stage/code/build1.sh $f $p $stages $tag > /dev/null 2>&1
done; done
echo "$(date -u +%T) done" >> $L
