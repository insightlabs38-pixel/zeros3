#!/bin/bash
W="$1";G="$2";P="$W/statstree973-native"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_973_ROOT="$W"
export ZEROS3_973_STORE="$W/fixture-tmp-973/native-store" ZEROS3_973_RECEIPT="$P/baseline-full-stats.json"
if [ -e "$ZEROS3_973_STORE" ];then echo "scratch already exists; do not overwrite" >&2;exit 2;fi
r=0
for arm in stock cand;do
 D=/tmp/zs-statstree973-stock;test "$arm" = stock || D=/tmp/zs-statstree973-src
 B=/tmp/zs-statstree973-$arm.test
 find /tmp/zs135-gocache -type f -name '*-d' -size +2M -mmin +5 -delete
 git hash-object "$D/zeros3.go"> "$P/$arm-engine.txt"
 (cd "$D";go test -c -o "$B" *.go)> "$P/$arm-build.txt" 2>&1;r=$?;echo "$r">"$P/$arm-build.exit";if [ "$r" != 0 ];then break;fi
done
if [ "$r" = 0 ];then (cd /tmp/zs-statstree973-stock;GOGC=90 ZEROS3_973_MODE=setup /tmp/zs-statstree973-stock.test -test.run '^TestBacklogStatsTree973$' -test.v -test.timeout=20m)> "$P/setup.txt" 2>&1;r=$?;echo "$r">"$P/setup.exit";fi
if [ "$r" = 0 ];then
 for arm in stock cand cand stock;do
  mode=compare;if [ "$arm" = stock ] && [ ! -f "$ZEROS3_973_RECEIPT" ];then mode=record;fi
  count=0;test ! -f "$P/$arm-0.exit" || count=1
  (cd /tmp/zs-statstree973-stock;GOGC=90 ZEROS3_973_MODE="$mode" /tmp/zs-statstree973-$arm.test -test.run '^TestBacklogStatsTree973$' -test.v -test.timeout=20m)> "$P/$arm-$count.txt" 2>&1;r=$?;echo "$r">"$P/$arm-$count.exit";if [ "$r" != 0 ];then break;fi
 done
fi
rm -f /tmp/zs-statstree973-stock.test /tmp/zs-statstree973-cand.test
exit "$r"
