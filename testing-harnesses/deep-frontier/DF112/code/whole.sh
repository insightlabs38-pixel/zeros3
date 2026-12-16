#!/bin/bash
# whole.sh TAG STORE... : interleaved whole-read passes (fresh store per read, page cache warm), arms base / redecode / first-decode
tag=$1; shift
for st in "$@"; do fam=${st%%.*}
  for r in 1 2; do for arm in c2:0 c5:0 c5:1 c5:1 c5:0 c2:0; do bin=${arm%%:*}; v=${arm##*:}
    DF112_V=$v DF112_COLDN=1 DF112_WARM=1 F38_KEEP=$PWD/stores/$st F38_MANIFEST=data/$fam.tsv ./lab.$bin -test.run '^TestDF112Cold$' 2>&1 | grep '^DF112WHOLE' | sed "s/^/$st\t$bin.v$v\t$r\t/"
  done; done
done > out/whole-$tag.tsv
