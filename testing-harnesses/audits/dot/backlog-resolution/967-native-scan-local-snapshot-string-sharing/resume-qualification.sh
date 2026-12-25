#!/bin/bash
W="$1";G="$2";P="$W/snaplocal967-native";D=/tmp/zs-snaplocal967-src;B=/tmp/zs-snaplocal967.test;R=/tmp/zs-snaplocal967-race.test;S=/tmp/zs-base171/zeros3.go
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_967_ROOT="$W"
# Prior exact producer identity update and zero-fuzz replay completed.
# Keep only the build result for this resumption, clean derived old cache.
B="$W/fixture-tmp-967/qual967.test";R="$W/fixture-tmp-967/race967.test"
find /tmp/zs135-gocache -type f -size +1M -name '*-d' -mmin +1 -delete
df -h /tmp "$W" >"$P/retry-space.txt"
(cd "$D";go test -c -o "$B" *.go)> "$P/qual-build.txt" 2>&1;r=$?;echo "$r">"$P/qual-build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-967" GOGC=90 ZEROS3_967_DIRECT_COST=1 "$B" -test.run '^Test(BacklogSnapMemo967|DF45ProducerIdentity|DF93SnapshotRootMemo|DF93StatsSnapshotRoots)$' -test.v -test.timeout=20m)> "$P/qual-panel.txt" 2>&1;r=$?;echo "$r">"$P/qual-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-967" GOGC=90 ZEROS3_967_DIRECT_COST=1 ZEROS3_967_DENSE=1 "$B" -test.run '^TestBacklogSnapMemo967$' -test.v -test.timeout=20m)> "$P/qual-dense.txt" 2>&1;r=$?;echo "$r">"$P/qual-dense.exit";fi
rm -f "$B"
find /tmp/zs135-gocache -type f -size +1M -name '*-d' -mmin +1 -delete
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-967" GOGC=55 ZEROS3_967_RACE_SMALL=1 "$R" -test.run '^Test(BacklogSnapMemo967|DF93SnapshotRootMemo|DF93StatsSnapshotRoots)$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
rm -f "$R";exit "$r"
