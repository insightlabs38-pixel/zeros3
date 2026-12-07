#!/bin/bash
# usage: ab.sh rounds binA binB ...; per round, each binary codes the panel once (in-process reps DF51_REPS)
S=$(dirname $0); R=$1; shift
for r in $(seq $R); do for b in "$@"; do
  DF51_IN=${DF51_IN:-$S/in/gnet.txt,$S/in/logs.json,$S/in/zsrc.txt,$S/in/bin.bin} taskset -c ${CORE:-2} $S/$b -test.run TestDF51LZRCLab 2>&1 | grep DF51LAB | sed "s/^/$b\tr$r\t/"
done; done
