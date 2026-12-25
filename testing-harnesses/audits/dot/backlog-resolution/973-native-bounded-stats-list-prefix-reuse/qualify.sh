#!/bin/bash
W="$1";G="$2";P="$W/statstree973-native";D=/tmp/zs-statstree973-src;S=/tmp/zs-base171/zeros3.go
B=/tmp/zs-statstree973-qual.test;T=/tmp/zs-statstree973-stock.test;R=/tmp/zs-statstree973-race.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_973_ROOT="$W"
export ZEROS3_973_STORE="$W/fixture-tmp-973/native-store" ZEROS3_973_RECEIPT="$P/baseline-full-stats.json"
r=0
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/qual-setup-build.txt" 2>&1;r=$?;echo "$r">"$P/qual-setup-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" >"$P/engine-git.txt";sha256sum "$D/zeros3.go" >"$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go "$S" "$D/zeros3.go" >"$P/native.patch";test "$?" -lt 2||exit 1
 replay=$(mktemp -d /tmp/zs973-replay-XXXX);cp "$S" "$replay/zeros3.go"
 (cd "$replay";patch --fuzz=0 -p1 < "$P/native.patch" && cmp zeros3.go "$D/zeros3.go" && git hash-object zeros3.go && sha256sum zeros3.go)> "$P/exact-replay.txt" 2>&1;r=$?;echo "$r">"$P/exact-replay.exit";rm -f "$replay/zeros3.go";rmdir "$replay"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/qual-build.txt" 2>&1;r=$?;echo "$r">"$P/qual-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_973_MODE=compare "$B" -test.run '^Test(BacklogStatsTree973|DF45ProducerIdentity|DF93StatsSnapshotRoots|Stats_ExactSharingArrangement|Stats_ReclaimableAfterDelete|Stats_JSONFieldNamesMatchSpec|Concurrency_StatsDuringWrites)$' -test.v -test.timeout=20m)> "$P/qual-panel.txt" 2>&1;r=$?;echo "$r">"$P/qual-panel.exit";fi
# Additional no-duplicate-paged and conventional flat control, same fixture
# across stock/qualified candidate. Preserve original high-reuse fixture.
if [ "$r" = 0 ];then
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 (cd /tmp/zs-statstree973-stock;go test -c -o "$T" *.go)> "$P/low-stock-build.txt" 2>&1;r=$?;echo "$r">"$P/low-stock-build.exit"
fi
if [ "$r" = 0 ];then
 export ZEROS3_973_STORE="$W/fixture-tmp-973/native-store-low" ZEROS3_973_RECEIPT="$P/low-baseline-full-stats.json" ZEROS3_973_LOW_REUSE=1
 if [ ! -e "$ZEROS3_973_STORE" ];then (cd /tmp/zs-statstree973-stock;GOGC=90 ZEROS3_973_MODE=setup "$T" -test.run '^TestBacklogStatsTree973$' -test.v -test.timeout=20m)> "$P/low-setup.txt" 2>&1;r=$?;echo "$r">"$P/low-setup.exit";fi
 for arm in stock cand cand stock;do
  if [ "$r" != 0 ];then break;fi
  mode=compare;exe="$B";if [ "$arm" = stock ];then exe="$T";test -f "$ZEROS3_973_RECEIPT" || mode=record;fi
  q=0;test ! -f "$P/low-$arm-0.exit" || q=1
  (cd "$D";GOGC=90 ZEROS3_973_MODE="$mode" "$exe" -test.run '^TestBacklogStatsTree973$' -test.v -test.timeout=20m)> "$P/low-$arm-$q.txt" 2>&1;r=$?;echo "$r">"$P/low-$arm-$q.exit"
 done
fi
rm -f "$B" "$T"
if [ "$r" = 0 ];then
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit"
fi
if [ "$r" = 0 ];then
 export ZEROS3_973_STORE="$W/fixture-tmp-973/native-store" ZEROS3_973_RECEIPT="$P/baseline-full-stats.json" ZEROS3_973_RACE=1
 (cd "$D";GOGC=55 ZEROS3_973_MODE=compare "$R" -test.run '^Test(BacklogStatsTree973|DF93StatsSnapshotRoots|Stats_ExactSharingArrangement|Concurrency_StatsDuringWrites)$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit"
fi
rm -f "$R";exit "$r"
