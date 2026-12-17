#!/bin/bash
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF116/code/build.sh
for fam in d-pythia d-pythiax h-p31 h-p31x h-p70 h-p70x c-rand; do for pol in default hot; do for arm in base cand3; do
  [ $fam = d-pythia ] && [ $arm = base ] && continue
  echo "== $fam $pol $arm"; $B $fam $pol og $arm | grep -E 'optimize|BYTES.g|CHECK|FAIL|panic'
done; done; done
