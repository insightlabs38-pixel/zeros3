#!/bin/sh
# Interleaved A/B of peer repair: ab.sh <scratch> <store-build-dir> <damage> <seeds> <out.jsonl>
# Arms: base (baseline lab binary), cand (candidate), base-aa (baseline again, A/A). One process per run,
# rotated order per seed, same damage per seed; the peer is a separate `zeros3 serve` of the candidate.
# BASE=<lab binary> replaces the baseline arm (e.g. an earlier DF120 checkpoint); READER=true times readers.
S=$1; SRC=$2; DMG=$3; SEEDS=$4; OUT=$5
i=0
for seed in $SEEDS; do
  set -- base cand base-aa
  case $((i % 3)) in 1) set -- cand base-aa base;; 2) set -- base-aa base cand;; esac
  for arm in "$@"; do
    bin=${BASE:-$S/lab-base.test}; [ "$arm" = cand ] && bin=$S/lab-cand.test
    F37_REP='{"src":"'$SRC'","work":"'$S'/rep/w","bin":"'$S'/zeros3-cand","damage":"'$DMG'","seed":'$seed',"arms":["incumbent"],"rtt_ms":1,"reader":'${READER:-false}',"out":"'$OUT'","label":"'$arm'"}' \
      $bin -test.run TestF37Repair -test.timeout 0 > /dev/null 2>&1 || echo "run $arm $seed exit $?" >&2
  done
  i=$((i+1))
done
