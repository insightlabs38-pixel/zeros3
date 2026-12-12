#!/bin/bash
# lab.sh BIN OUTDIR NAME FAMILY... (env passes DF84_*): one isolated lab process
B=$1; O=$2; N=$3; shift 3
F=$(for f in "$@"; do printf '/home/user/fx/mf/%s.tsv,' $f; done); F=${F%,}
mkdir -p $O; cd $O
DF84_FX=$F timeout ${LABTO:-60m} $B -test.run TestDF84Lab -test.v -test.timeout ${LABTO:-60m} 2>&1 | grep -v '^=== \|^--- ' | cut -c1-2000 > $N.log
grep -v DF84OPTREP $N.log | sed "s/^/$N\t/"
