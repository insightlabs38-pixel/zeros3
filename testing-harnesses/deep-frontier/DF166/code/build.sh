#!/bin/bash
# build.sh: compile the lab against both arms (see run.sh for the layout).
S=$(dirname "$0"); cd /home/user/zeros3; D=testing-harnesses/deep-frontier/DF166; cp zeros3.go $S/cand/
for a in pin cand; do cp $D/code/zeros3_df166lab_test.go.txt $S/$a/zeros3_df166lab_test.go; cp $D/code/shim_$a.go.txt $S/$a/zeros3_df166shim_test.go; (cd $S/$a && go test -tags df166lab -c -o ../lab.$a .) & done; wait
