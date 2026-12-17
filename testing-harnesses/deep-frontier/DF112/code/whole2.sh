#!/bin/bash
# whole2.sh TAG A B STORE... : interleaved whole-read passes A B B A A B B A (fresh store per read, page cache warm)
tag=$1; A=$2; B=$3; shift 3
for st in "$@"; do fam=${st%%.*}
  for r in 1 2; do for bin in $A $B $B $A; do
    DF112_COLDN=1 DF112_WARM=1 F38_KEEP=$PWD/stores/$st F38_MANIFEST=data/$fam.tsv ./lab.$bin -test.run '^TestDF112Cold$' 2>&1 | grep '^DF112WHOLE' | sed "s/^/$st\t$bin\t$r\t/"
  done; done
done > out/whole2-$tag.tsv
