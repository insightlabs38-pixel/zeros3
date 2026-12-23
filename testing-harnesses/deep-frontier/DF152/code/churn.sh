#!/bin/bash
# churn.sh ARM K: one run of TestDF27OnlineOptimizeChurn on the pin or the candidate
o=$S/out/tests/churn/$1-$2.txt; if [ $1 = pin ]; then cd $S/wt; b=pinroot; else cd /home/user/zeros3; b=root; fi
$S/bin/$b.test -test.run '^TestDF27OnlineOptimizeChurn$' > $o 2>&1 && echo "$1 pass" || echo "$1 FAIL $(grep _test.go $o | head -1 | cut -c1-200)"
