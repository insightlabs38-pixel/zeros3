#!/bin/bash
# life.sh ARM SET FAMILY SCEN N [KEEP]: one lifecycle run of $S/ARM.test, results in $S/o/ARM-FAMILY-SCEN.json, store kept in $S/st
o=$1-$3-$4; cd $S; DF154_DIR=$S/c/$2/$3 DF154_SCEN=$4 DF154_N=$5 DF154_KEEP=${6:-6} DF154_STORE=$S/st/$o DF154_OUT=$S/o/$o.json ./$1.test -test.run '^TestDF154Life$' -test.timeout 0 $PROF > $S/o/$o.log 2>&1
echo "$o exit $? $(tail -c 300 $S/o/$o.log | tr '\n' ' ')"
