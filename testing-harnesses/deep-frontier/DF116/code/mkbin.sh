#!/bin/bash
# mkbin.sh WT NAME [cand]: build the lab binary of engine worktree WT as $W/bin/NAME.test (lab tag df116lab);
# cand adds the candidate-only tests (zeros3_df116labc_test.go.txt).
set -e
W=${W:-/home/user/df116}; C=$(dirname $(readlink -f $0)); mkdir -p $W/bin
cp $C/zeros3_df116lab_test.go.txt $1/zeros3_df116lab_test.go
[ "${3:-}" = cand ] && cp $C/zeros3_df116labc_test.go.txt $1/zeros3_df116labc_test.go
(cd $1 && go test -tags df116lab -c -o $W/bin/$2.test .); rc=$?
rm -f $1/zeros3_df116lab_test.go $1/zeros3_df116labc_test.go
exit $rc
