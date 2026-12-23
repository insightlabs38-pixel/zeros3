#!/bin/bash
# srv2.sh OUT CORPUS BIN...: retained collections over S3 with online maintenance, one run after another; work directories are kept
S=${S:?}; o=$1 c=$2; shift 2; k=0; for b in "$@"; do k=$((k+1)); w=$S/w/$(basename $o)-$k; mkdir -p $w; GOMAXPROCS=4 $S/bin/colpanel -lane col -online -sys zeros3 -bin $S/bin/zeros3-$b -arm $b -clean=false -work $w -out $o -corpus $c > $o-$k.log 2>&1 || echo "$b FAILED: $(tail -c 300 $o-$k.log)" >> $o.err; done; echo DONE >> $o.done
