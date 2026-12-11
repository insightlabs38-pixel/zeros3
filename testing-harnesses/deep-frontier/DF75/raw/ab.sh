#!/bin/bash
# DF75 publication A/B: arms "name:bin:env" interleaved per round; cohorts by COHORTS. Usage: ab.sh OUT ROUNDS arm...
O=$1; R=$2; shift 2; IO=$(dirname $0)/../iobench/iobench; FILES=$(dirname $0)/../c.files
mkdir -p $O
for r in $(seq 1 $R); do
 arms=("$@"); k=$(( (r-1) % ${#arms[@]} )); arms=("${arms[@]:$k}" "${arms[@]:0:$k}"); if [ $((r%2)) = 0 ]; then arms=($(printf '%s\n' "${arms[@]}" | tac)); fi
 for c in ${COHORTS:-c1 c16 v4 s4k m256 big}; do
  case $c in
   c1) args=(-content files -files $FILES -conc 1);;
   c16) args=(-content files -files $FILES -conc 16);;
   v4) args=(-n 150 -size 4096 -versions 4 -edit 0.05 -delete 0.3 -conc 4 -seed 2701);;
   s4k) args=(-n 2000 -size 4096 -content rand -conc 4 -seed 2704);;
   m256) args=(-n 400 -size 262144 -content rand -conc 32 -seed 2705);;
   big) args=(-n 20 -size 2097152 -content rand -conc 4 -seed 2702);;
  esac
  for a in "${arms[@]}"; do
   IFS=: read name bin env <<< "$a"
   st=$O/st; rm -rf $st
   $IO put -bin $bin -store $st -dev vda -out $O/put.jsonl -label "$c|$name|r$r" ${env:+-env "$env"} "${args[@]}" > /dev/null 2>&1 || echo "PUTFAIL $c $name r$r"
   echo "{\"label\":\"$c|$name|r$r\",\"du\":$(du -sb $st | cut -f1)}" >> $O/foot.jsonl
  done
 done
done
rm -rf $O/st
echo DONE
