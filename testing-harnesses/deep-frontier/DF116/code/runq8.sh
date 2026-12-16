#!/bin/bash
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF116/code/build.sh
export DF116_MAINT_LATER_H=2
for fam in d-blogs d-posts d-papers; do for arm in base cand8; do
  echo "== $fam default $arm later2h"; $B $fam default og $arm | grep -E 'optimize|BYTES.g|CHECK|FAIL|panic'
done; done
