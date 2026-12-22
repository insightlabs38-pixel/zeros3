#!/bin/bash
# mkstore.sh BIN CORPUS SUBDIR STORE: every file below CORPUS/SUBDIR ingested once, no maintenance
$S/bin/s3panel -lane import -sys zeros3 -bin $S/bin/zeros3-$1 -arm mk -clean=false -work $S/w/mk -out $S/out/mk.jsonl -corpus $2 -only $3 > $S/out/mk.txt 2>&1 || tail -c 500 $S/out/mk.txt
mkdir -p $S/st; rm -rf $S/st/$4; mv $S/w/mk/store $S/st/$4
