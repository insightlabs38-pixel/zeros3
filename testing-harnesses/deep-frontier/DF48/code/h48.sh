#!/bin/bash
# h48 confirmation runner: code/h48.sh OUTDIR BASE_TEST CAND_TEST
# 3 reps, arm order rotated per rep, families small/mixed/versioned, seeds 4801..4803.
set -u
out=$1; base=$2; cand=$3; mkdir -p "$out"
fams="small:100000 mixed:15000 versioned:20000"
for rep in 1 2 3; do
  seed=$((${H48_SEED0:-4800}+rep))
  for f in $fams; do
    if [ $((rep%2)) = 1 ]; then arms="base cand"; else arms="cand base"; fi
    for arm in $arms; do
      b=$cand; [ $arm = base ] && b=$base
      o="$out/${f%%:*}-$arm-r$rep.tsv"
      [ -s "$o" ] && grep -q '^PASS' "$o" && continue
      ZEROS3_DF48_LIFE="$f:$seed" "$b" -test.run '^TestDF48Life$' -test.timeout 60m > "$o" 2>&1
      echo "$(date -u +%H:%M:%S) $f $arm r$rep $(tail -1 "$o")"
    done
  done
done
