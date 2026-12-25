#!/bin/bash
W="$1";G="$2";P="$W/snapcatalog989-native";export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_989_ROOT="$W"
r=0
for arm in stock cand;do
 D=/tmp/zs-snapcatalog989-stock;test "$arm" = stock || D=/tmp/zs-snapcatalog989-src;B="$W/fixture-tmp-989/$arm.test"
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 git hash-object "$D/zeros3.go">"$P/$arm-engine.txt"
 (cd "$D";go test -c -o "$B" *.go)> "$P/$arm-build.txt" 2>&1;r=$?;echo "$r">"$P/$arm-build.exit";if [ "$r" != 0 ];then break;fi
done
if [ "$r" = 0 ];then
 for geom in sparse dense low;do
  de=;lo=;test "$geom" != dense || de=1;test "$geom" != low || lo=1
  for arm in stock cand;do
   D=/tmp/zs-snapcatalog989-stock;test "$arm" = stock || D=/tmp/zs-snapcatalog989-src;B="$W/fixture-tmp-989/$arm.test"
   (cd "$D";TMPDIR="$W/fixture-tmp-989" GOGC=90 ZEROS3_989_DENSE="$de" ZEROS3_989_LOW_BUDGET="$lo" "$B" -test.run '^TestBacklogSnapCatalog989$' -test.v -test.timeout=20m)> "$P/$arm-$geom.txt" 2>&1;r=$?;echo "$r">"$P/$arm-$geom.exit";if [ "$r" != 0 ];then break 2;fi
  done
 done
fi
rm -f "$W/fixture-tmp-989/stock.test" "$W/fixture-tmp-989/cand.test"
exit "$r"
