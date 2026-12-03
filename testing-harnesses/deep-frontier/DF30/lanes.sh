#!/bin/bash
# lanes.sh FAMILIES OUTTAG -- build fixtures, run DF30 lanes, cold-recode, per family (W: work dir)
w=${W:-/tmp/df30}
mkdir -p $w/raw $w/cold
export ZEROS3_B6_FX=$w/fx ZEROS3_B6_CORPUS=$w/c
for F in $(echo $1 | tr , ' '); do
  ZEROS3_B6_FAMILIES=$F $w/p.test -test.run '^TestDF30Build$' > $w/raw/build-$F.log 2>&1
  t0=$(date +%s); env ZEROS3_B6_FAMILIES=$F ZEROS3_B6_OUT=$w/raw/lanes-$2.jsonl ZEROS3_B6_LANES=${LANES:-cdc,d29-mixed,def-mixed,d29-archive,def-archive} \
    $w/p.test -test.run '^TestDF30Lanes$' -test.v -test.timeout 6h > $w/raw/lanes-$F.log 2>&1; echo "$F lanes wall $(( $(date +%s)-t0 )) s" >> $w/raw/time-$2.txt
  for d in $w/fx/$F/*; do Z=$w/zeros3 ${REPO:-.}/testing-harnesses/deep-frontier/DF25/cold.sh $d $w/cold/$F-$(basename $d); done | sed "s#$w/fx/##" >> $w/raw/cold-$2.txt
  rm -rf $w/cold/$F-*
  echo "$F done $(date -u +%H:%M:%S)" >> $w/raw/progress-$2.txt
done
