#!/bin/bash
# holdout.sh LAB: frozen F25 holdout runs (HOLDOUT.md), 3 rounds, family order rotated per round
LAB=$1; cd /home/user/w
F=(h-vuesfc h-vuecore h-typebox h-spdx)
for r in 1 2 3; do
  for i in 0 1 2 3; do
    f=${F[$(( (i + r - 1) % 4 ))]}; d=/home/user/w/dump/hold.$f; rm -rf $d
    F25_XL=1 F25_XLW=1024 F25_XLH_L=16,256,1024 F25_MANIFEST=hold/$f/manifest.tsv F25_STAGES=ogc F25_POLICY=deep F25_DUMP=$d \
      python3 -I /home/user/f25/code/ru.py runs/hold/$f.r$r.txt -- $LAB -test.run '^TestF25Lab$' -test.timeout 0
    echo "r$r $f $(grep -c '^PASS' runs/hold/$f.r$r.txt) $(grep F25RU runs/hold/$f.r$r.txt)" >> runs/hold/holdout.log
  done
done
