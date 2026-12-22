#!/bin/bash
# lab.sh NAME: build the working tree's lab binary as bin/lab-NAME
S=${S:?scratch directory}; R=/home/user/zeros3; W=$S/new
mkdir -p $W; cp $R/zeros3_df131_test.go $W/ov.go.x; cp $R/zeros3.go $R/go.mod $W/; rm -rf $W/testing-harnesses $W/testdata; ln -s $R/testing-harnesses $W/testing-harnesses 2>/dev/null; ln -s $R/testdata $W/testdata; cp $S/base/zeros3*_test.go $W/ ; mv $W/ov.go.x $W/zeros3_df131_test.go; cp $R/testing-harnesses/deep-frontier/DF134/code/zeros3_df134lab_test.go.txt $W/zeros3_df134lab_test.go; cd $W && go test -tags df134lab -c -o $S/bin/lab-$1 .
