#!/bin/bash
# col.sh BIN ARM CORPUS_DIR OUT [flags]: one retained-collection lifecycle (S: scratch with bin/)
$S/bin/colpanel -lane col -online -sys zeros3 -bin $S/bin/zeros3-$1 -arm $2 -clean=false -work $S/w/col-$2 -out $4 -corpus $3 "${@:5}" > $S/out/col-$2.txt 2>&1 || { echo "$2 FAILED"; tail -c 500 $S/out/col-$2.txt; }
