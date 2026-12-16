#!/bin/bash
# mkbin.sh WT NAME: build the lab binary of engine worktree WT as $W/bin/NAME.test (lab tag df116lab)
set -e
W=${W:-/home/user/df116}; C=$(dirname $(readlink -f $0)); mkdir -p $W/bin
cp $C/zeros3_df116lab_test.go.txt $1/zeros3_df116lab_test.go
(cd $1 && go test -tags df116lab -c -o $W/bin/$2.test .)
rm $1/zeros3_df116lab_test.go
