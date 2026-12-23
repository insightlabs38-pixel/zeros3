#!/bin/bash
# build.sh ARM: engine of the working tree with the lab, into $S/bin/ARM.test (and zeros3-ARM)
set -e; S=${S:?}; t=$S/t/$1; rm -rf $t; mkdir -p $t; cp /home/user/zeros3/{zeros3.go,go.mod} $t; cp /home/user/zeros3/testing-harnesses/deep-frontier/DF152/code/*lab_test.go.txt $t 2>/dev/null || true
for f in $S/lab/*_test.go; do cp $f $t; done
rm -f $t/*.txt; cd $t; CGO_ENABLED=0 go test -c -tags df129lab,df152lab -o $S/bin/$1.test . & CGO_ENABLED=0 go build -o $S/bin/zeros3-$1 /home/user/zeros3/zeros3.go & wait %1; wait %2
