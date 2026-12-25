#!/bin/bash
W="$1"; G="$2"; P="$W/snapcatalog989-native"; export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_989_ROOT="$W"
for arm in stock cand;do
 D=/tmp/zs-snapcatalog989-stock;test "$arm" = stock || D=/tmp/zs-snapcatalog989-src; B="$W/fixture-tmp-989/$arm.test"
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 (cd "$D";go test -c -o "$B" *.go)> "$P/$arm-pressure-build.txt" 2>&1;r=$?;echo "$r">"$P/$arm-pressure-build.exit";test "$r" = 0 || exit "$r"
done
for geom in pressure low dense sparse;do
 de=;lo=;pr=;test "$geom" != dense || de=1;test "$geom" != low || lo=1;test "$geom" != pressure || pr=1
 for arm in stock cand;do
 D=/tmp/zs-snapcatalog989-stock;test "$arm" = stock || D=/tmp/zs-snapcatalog989-src;B="$W/fixture-tmp-989/$arm.test"
 (cd "$D";TMPDIR="$W/fixture-tmp-989" GOGC=90 ZEROS3_989_DENSE="$de" ZEROS3_989_LOW_BUDGET="$lo" ZEROS3_989_PRESSURE="$pr" "$B" -test.run '^TestBacklogSnapCatalog989$' -test.v -test.timeout=20m)> "$P/$arm-v2-$geom.txt" 2>&1;r=$?;echo "$r">"$P/$arm-v2-$geom.exit";if [ "$r" != 0 ];then exit "$r";fi
 done
done
rm -f "$W/fixture-tmp-989/stock.test" "$W/fixture-tmp-989/cand.test"
