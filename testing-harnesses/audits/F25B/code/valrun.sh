#!/bin/bash
# valrun.sh: the frozen validation pipeline (frozen_validation.py RULE) for every v- family, then the dev panel patched.
cd /home/user/w
V="v-alpine v-pako v-flask v-xterm v-serdejson v-pillowbin"
D="d-jquery d-lodash d-coll d-pyreq d-gomod d-cratesrc d-wheelbin d-caniuse d-esbuild"
for f in $D; do for m in "0 0" "1 1"; do set -- $m; F25B_SHARED=$1 F25B_EXACT=$2 F25B_STORE=st/$f.rg F25B_READS=2000 F25B_VARIANTS=none,engine /home/user/bin/lab58p.test -test.run "TestF25BCold$" -test.v > runs/sel/$f.s$1e$2.txt 2>&1; done; done
cd /home/user/w
for f in $V; do
  ZEROS3_RECORD_GROUPS=1 LAB=/home/user/bin/lab58b.test /home/user/f25b/code/panel.sh rg deep $f
  ZEROS3_RECORD_GROUPS=1 LAB=/home/user/bin/lab58p.test /home/user/f25b/code/panel.sh rgp deep $f
  for m in "0 0" "1 1"; do set -- $m
    F25B_SHARED=$1 F25B_EXACT=$2 F25B_STORE=st/$f.rg F25B_READS=2000 F25B_VARIANTS=none,engine \
      /home/user/bin/lab58p.test -test.run 'TestF25BCold$' -test.v > runs/sel/$f.s$1e$2.txt 2>&1
  done
  python3 -I /home/user/f25b/code/ana25b.py /home/user/w/fam/$f/manifest.tsv > runs/$f.ana.txt 2>&1
done
for f in $D; do ZEROS3_RECORD_GROUPS=1 LAB=/home/user/bin/lab58p.test /home/user/f25b/code/panel.sh rgp deep $f; done
echo VALDONE >> runs/panel.log
