#!/usr/bin/env bash
# ab.sh REPS STORE... : interleaved A/B and A/A of verify -deep (lab test binaries built with -tags df97lab:
# $BASE = incumbent at the baseline, $CAND = candidate). Arms rotate per repetition (A B A', B A' A, A' A B).
# Prints one line per run: store rep arm cpu wall hwm rchar dig.
set -u
BASE=${BASE:-/home/user/fx97/bin/base.test} CAND=${CAND:-/home/user/fx97/bin/cand.test}
reps=$1; shift
for st in "$@"; do
  for r in $(seq 1 $reps); do
    case $((r % 3)) in 1) arms="A B A2";; 2) arms="B A2 A";; 0) arms="A2 A B";; esac
    for a in $arms; do
      bin=$BASE; [ $a = B ] && bin=$CAND
      l=$(DF97_STORE=$st $bin -test.run '^TestDF97Verify$' -test.v 2>/dev/null | grep '^DF97RUN')
      echo "$(basename $st) $r $a $(grep -o 'cpu=[^ ]*\|wall=[^ ]*\|hwm_kib=[^ ]*\|alloc=[^ ]*\|rchar=[^ ]*\|issues=[^ ]*\|dig=[^ ]*' <<<"$l" | tr '\n' ' ')"
    done
  done
done
