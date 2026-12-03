#!/bin/bash
# F15 engine cold stores for one binary over every lane store: Z=<engine binary> OUT=<dir> W=workdir.
W=${W:?set W}; Z=${Z:?set Z}; OUT=${OUT:?set OUT}; mkdir -p $OUT
for f in ${FAMS:-jsonA npmA binA ts-js esb-elf bert rnd tgz npmB jsonB binB can-json rollup-node}; do for l in cdc def-archive; do
  [ -d $W/fx/$f/$l ] && Z=$Z bash $(dirname $0)/cold_rebalance.sh $W/fx/$f/$l $OUT/$f-$l
done; done
