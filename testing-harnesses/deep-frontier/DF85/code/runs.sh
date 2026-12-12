#!/bin/bash
# Reproduces DF85 raw/ (run from a scratch dir holding fam/ from the F29 fetchers; BASE/CAND are engine trees).
# Build: code/lab.sh $BASE base ./base.test ; code/lab.sh $CAND cand ./cand.test
run() { DF85_MAXLIVE=${ML:-50} DF85_MANIFEST="$3" DF85_SCRIPT="$4" ./$1.test -test.run '^TestDF85Lab$' -test.v -test.timeout 3h 2>&1 | grep -v '^=== ' > runs/$2-$1.txt; }
mkdir -p runs
for a in base cand; do   # small-store.tsv (passes after each idle gap, as the hourly runner does)
  run $a low1h synth:text:3000 "loop:150:putN:20;passN:2;clock:1h;passN:2,dissect:end,reads:2000,reopen,reopen,reopen,pass,pass"
  run $a low24h synth:text:3000 "loop:150:putN:20;passN:2;clock:24h;passN:2,dissect:end,reads:2000,reopen,reopen,reopen,pass,pass"
  run $a tiny1h synth:text:3000 "loop:1500:putN:2;passN:2;clock:1h;passN:2,dissect:end,reads:2000,reopen,reopen,reopen,pass,pass"
  run $a tiny24h synth:text:3000 "loop:1500:putN:2;passN:2;clock:24h;passN:2,dissect:end,reads:2000,reopen,reopen,reopen,pass,pass"
  run $a stress6h synth:text:3000 "loop:3000:putN:1;passN:2;clock:6h;passN:2,dissect:end,reads:2000,reopen,reopen,reopen,pass,pass,pass"
  run $a rand24h synth:rand:3000 "loop:150:putN:20;passN:2;clock:24h;passN:2,dissect:end,reads:2000,reopen,reopen,reopen,pass,pass"
  for f in c-fastglob c-picomatch c-anyhow d-lodash d-pyreq d-gomod d-cratesrc d-jquery h-typebox h-vuecore; do  # families.tsv
    run $a fam24-$f fam/$f/manifest.tsv "put,conv,clock:24h,conv,dissect:a,reads:1000,prune:2,del:3,conv,clock:24h,conv,dissect:b,reopen,reopen,reopen"
  done
done
for ml in 0 50 75 90; do  # reclaim.tsv (cand engine; aged rows need aged-seam.patch.txt applied and DF85_AGEDW)
  ML=$ml run cand agA-$ml synth:zipf:2000:15000 "loop:50:putN:300;passN:2;prune:2;clock:12h;passN:2,dissect:end,conv,dissect:fin"
  ML=$ml run cand agB-$ml synth:zipf:4000:30000 "loop:60:putN:500;passN:2;prune:1;clock:24h;passN:2,dissect:end,conv,dissect:fin"
done
# oracle rows: the agA script with dissect:x after prune:2 in the loop; dead share = sum(pk_dead+sg_dead+units)/sum(alloc).
# ab-low24h.txt: low24h with reads:3000,reads:3000,reopen x3, base/cand interleaved 3 rounds.
