#!/bin/bash
# srv.sh OUT CORPUS BIN...: retained collections over S3 with online maintenance, one run after another
S=${S:?}; o=$1 c=$2; shift 2; for b in "$@"; do rm -rf $S/w/col; mkdir -p $S/w; GOMAXPROCS=4 $S/bin/colpanel -lane col -online -sys zeros3 -bin $S/bin/zeros3-$b -arm $b -clean=false -work $S/w/col -out $o -corpus $c > $S/out/srv-$b.log 2>&1 || echo "$b FAILED: $(tail -c 300 $S/out/srv-$b.log)" >> $o.err; done; echo DONE >> $o.done
