#!/bin/bash
# holdout_rg.sh LAB: HOLDOUT.md addendum A, 3 rounds, baseline and record groups interleaved, family order rotated
LAB=$1; cd /home/user/w
F=(h-vuesfc h-vuecore h-typebox h-spdx)
for r in 1 2 3; do
  for i in 0 1 2 3; do
    f=${F[$(( (i + r - 1) % 4 ))]}
    for v in base rg; do
      if [ $v = rg ]; then export ZEROS3_RECORD_GROUPS=1; else unset ZEROS3_RECORD_GROUPS; fi
      F25_OPTREP=1 F25_MANIFEST=hold/$f/manifest.tsv F25_STAGES=ogc F25_POLICY=deep \
        python3 -I /home/user/f25/code/ru.py runs/hold/$f.$v.r$r.txt -- $LAB -test.run '^TestF25Lab$' -test.timeout 0
      echo "r$r $f $v $(grep -c '^PASS' runs/hold/$f.$v.r$r.txt) $(grep F25RU runs/hold/$f.$v.r$r.txt)" >> runs/hold/holdout_rg.log
    done
  done
done
unset ZEROS3_RECORD_GROUPS
