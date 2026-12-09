#!/bin/bash
# panel.sh TAG POLICY fam... : TestF25Lab (stages ogc) per family, keeping the store in /home/user/w/st/<fam>.<TAG>
# env passes through (e.g. ZEROS3_RECORD_GROUPS=1). Receipts /home/user/w/runs/<fam>.<TAG>.txt
LAB=${LAB:-/home/user/bin/lab58b.test}; TAG=$1; POL=$2; shift 2
cd /home/user/eng
for f in "$@"; do
  st=/home/user/w/st/$f.$TAG; rm -rf $st; mkdir -p $st
  o=/home/user/w/runs/$f.$TAG.txt
  F25_KEEP=$st F25_OPTREP=1 F25_MANIFEST=/home/user/w/fam/$f/manifest.tsv F25_STAGES=ogc F25_POLICY=$POL F25_DUMP=${DUMP:+/home/user/w/dump/$f.$TAG} \
    python3 -I /home/user/f25b/code/ru.py $o -- $LAB -test.run '^TestF25Lab$' -test.timeout 0
  echo "$f $TAG $(grep -c '^PASS' $o) $(grep F25RU $o)" >> /home/user/w/runs/panel.log
done
