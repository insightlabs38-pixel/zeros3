#!/bin/bash
# mkbin.sh WT NAME [base]: build the lab binary of worktree WT as $W/bin/NAME.test (base: the baseline ablation stub)
set -e
W=${W:-/home/user/df110}; C=$(dirname $(readlink -f $0))
cp $C/zeros3_df110lab_test.go.txt $1/zeros3_df110lab_test.go
if [ "${3:-}" = base ]; then cp $C/zeros3_df110ablate_base_test.go.txt $1/zeros3_df110ablate_test.go; else cp $C/zeros3_df110ablate_test.go.txt $1/zeros3_df110ablate_test.go; fi
(cd $1 && go test -tags df110lab -c -o $W/bin/$2.test .)
rm $1/zeros3_df110lab_test.go $1/zeros3_df110ablate_test.go
