#!/bin/bash
# panel.sh LAB TAG POLICY STAGES fam...: one dissection run per family (receipts runs/<fam>.<STAGES>.<POLICY>.<TAG>.txt)
LAB=$1; TAG=$2; POL=$3; ST=$4; shift 4; cd /home/user/w
for f in "$@"; do
  o=runs/$f.$ST.$POL.$TAG.txt; d=/home/user/w/dump/$f.$POL.$TAG; rm -rf $d
  F25_MANIFEST=fam/$f/manifest.tsv F25_STAGES=$ST F25_POLICY=$POL F25_DUMP=$d python3 -I /home/user/f25/code/ru.py $o -- $LAB -test.run '^TestF25Lab$' -test.timeout 0
  echo "$f $(grep -c '^PASS' $o) $(grep F25RU $o)" >> runs/panel.log
done
