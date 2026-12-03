#!/bin/bash
# lanes.sh FAMILIES OUTTAG -- build fixtures, run DF29 lanes, cold-recode, per family
w=${W:-/tmp/df29}
export ZEROS3_B6_FX=$w/fx ZEROS3_B6_CORPUS=$w/c
for F in $(echo $1 | tr , ' '); do
  ZEROS3_B6_FAMILIES=$F $w/p.test -test.run '^TestDF29Build$' > $w/raw/build-$F.log 2>&1
  t0=$(date +%s); env ZEROS3_B6_FAMILIES=$F ZEROS3_B6_OUT=$w/raw/lanes-$2.jsonl ZEROS3_B6_LANES=cdc,d25-mixed,def-mixed,d25-archive,def-archive \
    $w/p.test -test.run '^TestDF29Lanes$' -test.v > $w/raw/lanes-$F.log 2>&1; echo "$F lanes wall $(( $(date +%s)-t0 )) s" >> $w/raw/time-$2.txt
  for d in $w/fx/$F/*; do Z=$w/zeros3 ${REPO:-.}/testing-harnesses/deep-frontier/DF25/cold.sh $d $w/cold/$F-$(basename $d); done | sed "s#$w/fx/##" >> $w/raw/cold-$2.txt
  rm -rf $w/cold/$F-*
  echo "$F done $(date -u +%H:%M:%S)" >> $w/raw/progress-$2.txt
done
