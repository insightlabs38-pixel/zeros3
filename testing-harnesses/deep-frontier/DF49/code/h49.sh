#!/bin/bash
# h49 confirmation runner: code/h49.sh OUTDIR BASE_TEST CAND_TEST
# 3 reps (H49_REPS), arm order alternated per rep, families tiny/media/history, seeds H49_SEED0+1..3 (default 4901..4903).
set -u
out=$1; base=$2; cand=$3; mkdir -p "$out"
fams=${H49_FAMS:-"tiny:150000 media:10000 history:24000"}
for rep in $(seq 1 ${H49_REPS:-3}); do
  seed=$((${H49_SEED0:-4900}+rep))
  for f in $fams; do
    if [ $((rep%2)) = 1 ]; then arms="base cand"; else arms="cand base"; fi
    for arm in $arms; do
      b=$cand; [ $arm = base ] && b=$base
      o="$out/${f%%:*}-$arm-r$rep.tsv"
      [ -s "$o" ] && grep -q '^PASS' "$o" && continue
      ZEROS3_DF49_LIFE="$f:$seed" "$b" -test.run '^TestDF49Life$' -test.timeout 90m > "$o" 2>&1
      echo "$(date -u +%H:%M:%S) $f $arm r$rep $(tail -1 "$o")"
    done
  done
done
