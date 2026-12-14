#!/bin/bash
# readq.sh TAG ARM "STORES..." : serial read runs with the caller's environment; log stage/raw/reads/queue.TAG.log
tag=$1; arm=$2; shift 2
log=/home/user/f34/stage/raw/reads/queue.$tag.log; mkdir -p $(dirname $log)
for s in "$@"; do echo "$(date -u +%T) $s" >> $log; /home/user/f34/stage/code/read1.sh $s $arm $s.$arm.$tag; done
echo "$(date -u +%T) done" >> $log
