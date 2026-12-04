#!/bin/bash
# DF27 lifecycle (engine test at 89cf2f4 + F17 research switches), caniuse-json only (GNU sed is unreachable here)
cd /home/user/wt/eng
for pf in 0 1; do for pol in eager bounded; do
  ZEROS3_F17_PINFREE=$pf ZEROS3_DF27_ROOT=/home/user/f17/df20 ZEROS3_DF27_SET=holdout ZEROS3_DF27_ONLY=caniuse-json ZEROS3_DF27_POLICY=$pol \
  ZEROS3_DF20_OUT=/home/user/f17/raw/df27-caniuse.jsonl /home/user/f17/bin/df27.test -test.run '^TestDF27Lifecycle$' -test.v -test.timeout 3h \
    > /home/user/f17/df27/lifecycle-$pol-pf$pf.log 2>&1
  echo "pf=$pf $pol: $(grep '^DF27_LIFECYCLE' /home/user/f17/df27/lifecycle-$pol-pf$pf.log | cut -c1-300)"
done; done
