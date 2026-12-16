#!/bin/bash
# read.sh BIN TAG fam pol [classes] : reads a copy of the store (MAN=fam2 reads only fam2's objects)
S=/tmp/claude-0/s/221257025015/scratchpad/f114
bin=$1; tag=$2; fam=$3; pol=$4; cls=${5:-edge,r4k,serial,whole}
src=$S/stores/$tag/$fam.$pol; tmp=$S/stores/rd.$$; rm -rf $tmp; cp -a $src $tmp
F39_MANIFEST=$S/data/${MAN:-$fam}.tsv F39_KEEP=$tmp F39_SEED=3939 F39_NREADS=${NREADS:-48} F39_CAP_S=${CAP:-60} F39_CLASSES=$cls $bin -test.run 'TestF39Read$' -test.v -test.timeout 2h 2>&1 | grep -E '^F39READ|FAIL|panic'
rm -rf $tmp
