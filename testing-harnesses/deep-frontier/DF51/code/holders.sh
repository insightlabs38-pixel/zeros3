#!/bin/bash
# holders.sh OUT FAM EPOCHS : one run each: inc, shared holders 2/3/4/6 (screen off), DF51_DEBUG lines kept
S=$(dirname $(readlink -f $0)); out=$1; fam=$2; ep=$3
for arm in inc h2 h3 h4 h6; do rm -rf $S/st-h-$fam
  sh=; h=; ns=; case $arm in h*) sh=1; h=${arm#h}; ns=1;; esac
  DF51_DEBUG=1 F16_NOSCREEN=$ns F16_SHARED=$sh F16_HOLDERS=$h F16_ARM=$arm F16_COLD=1 F16_EPOCHS=$ep F16_SEED=51 F16_CORPUS=$S/dev51 F16_FAMILY=$fam \
   F16_STORE=$S/st-h-$fam F16_OUT=$out.jsonl $S/life.test -test.run 'TestDF47Epochs$' -test.timeout 0 2>$out.$arm.dbg >/dev/null || echo FAIL $arm
done; rm -rf $S/st-h-$fam
