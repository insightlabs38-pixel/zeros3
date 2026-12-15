#!/bin/bash
# queue.sh "fam arm tag [ENV...]" ... : runs serially (no concurrent timed jobs); oracle arms read the family's arrival deaths.
for job in "$@"; do
  set -- $job; f=$1; a=$2; t=$3; shift 3
  extra=()
  [ "$a" = oracle ] && extra=(F40_DEATHS=/home/user/f40/runs/$f-arrival.rec.tsv)
  echo "$(date -u +%H:%M:%S) $f $a $t $*" >> /home/user/f40/runs/queue.log
  /home/user/f40/code/run1.sh $f $a $t "${extra[@]}" "$@" >> /home/user/f40/runs/queue.log 2>&1
done
echo "$(date -u +%H:%M:%S) queue done" >> /home/user/f40/runs/queue.log
