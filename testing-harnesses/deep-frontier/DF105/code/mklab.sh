#!/bin/bash
# mklab.sh DIR [REV]: scratch checkout of REV (default HEAD) with the DF105 lab seam and lab tests; builds DIR/lab.test.
set -e
D=$1; C=$(cd $(dirname $0) && pwd); R=$(git -C $C rev-parse --show-toplevel)
REV=${2:-$(git -C $R stash create)}; REV=${REV:-HEAD}  # default: the working tree
rm -rf $D; mkdir -p $D; git -C $R archive $REV | tar -x -C $D
python3 $C/mklab.py $D/zeros3.go
cp $C/df105sync.go.txt $D/zeros3_df105sync.go
for f in $C/zeros3_df105lab*_test.go.txt $C/../../DF101/code/zeros3_df101lab_test.go.txt; do cp $f $D/$(basename ${f%.txt}); done
(cd $D && go test -c -tags df105lab,df101lab -o lab.test .)
