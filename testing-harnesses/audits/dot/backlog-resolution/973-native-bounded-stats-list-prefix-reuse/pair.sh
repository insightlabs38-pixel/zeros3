#!/bin/bash
W="$1";G="$2";P="$W/statstree973-native";D=/tmp/zs-statstree973-paired;B="$W/fixture-tmp-973/pair973.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/pair-build.txt" 2>&1;r=$?;echo "$r">"$P/pair-build.exit"
if [ "$r" = 0 ];then
 for geom in high low;do
  suffix=;prefix=;if [ "$geom" = low ];then suffix=-low;prefix=low-;fi
  (cd "$D";GOGC=90 ZEROS3_973_PAIR_STORE="$W/fixture-tmp-973/native-store$suffix" ZEROS3_973_PAIR_RECEIPT="$P/${prefix}baseline-full-stats.json" "$B" -test.run '^TestBacklogStatsPair973$' -test.v -test.timeout=20m)> "$P/pair-$geom.txt" 2>&1;r=$?;echo "$r">"$P/pair-$geom.exit";if [ "$r" != 0 ];then break;fi
 done
fi
rm -f "$B";exit "$r"
