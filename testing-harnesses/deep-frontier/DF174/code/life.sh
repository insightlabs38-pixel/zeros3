#!/bin/bash
# life.sh ARM POL FAM [QUIET]: one life cycle with binary ARM.test
S=$(cd $(dirname $0); pwd); export TMPDIR=$S/tmp
rm -f $S/out/$1.$2.$3.jsonl; mkdir -p $S/out
LAB_DIR=$S/life/$3 LAB_ARM=$1.$2 LAB_POL=$2 LAB_OPT=1 LAB_DAYS=1 LAB_QUIET=${4:-15} LAB_OUT=$S/out/$1.$2.$3.jsonl GOMAXPROCS=2 timeout ${T:-1500} $S/$1.test -test.run 'TestDF174Life$' -test.timeout 1h > $S/out/$1.$2.$3.log 2>&1 || tail -3 $S/out/$1.$2.$3.log
