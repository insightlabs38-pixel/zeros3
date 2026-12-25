#!/bin/bash
W="$1";G="$2";P="$W/snaplocal967-native";D=/tmp/zs-snaplocal967-src;B=/tmp/zs-snaplocal967.test;R=/tmp/zs-snaplocal967-race.test;S=/tmp/zs-base171/zeros3.go
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_967_ROOT="$W"
find /tmp/zs135-gocache -type f -size +1M -name '*-d' -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" >"$P/engine-git.txt";sha256sum "$D/zeros3.go" >"$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go "$S" "$D/zeros3.go" >"$P/native.patch";test "$?" -lt 2||exit 1
 replay=$(mktemp -d /tmp/zs967-replay-XXXX);cp "$S" "$replay/zeros3.go"
 (cd "$replay";patch --fuzz=0 -p1 < "$P/native.patch" && cmp zeros3.go "$D/zeros3.go" && git hash-object zeros3.go && sha256sum zeros3.go)> "$P/exact-replay.txt" 2>&1;r=$?;echo "$r">"$P/exact-replay.exit";rm -f "$replay/zeros3.go";rmdir "$replay"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/qual-build.txt" 2>&1;r=$?;echo "$r">"$P/qual-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-967" GOGC=90 ZEROS3_967_DIRECT_COST=1 "$B" -test.run '^Test(BacklogSnapMemo967|DF45ProducerIdentity|DF93SnapshotRootMemo|DF93StatsSnapshotRoots)$' -test.v -test.timeout=20m)> "$P/qual-panel.txt" 2>&1;r=$?;echo "$r">"$P/qual-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-967" GOGC=90 ZEROS3_967_DIRECT_COST=1 ZEROS3_967_DENSE=1 "$B" -test.run '^TestBacklogSnapMemo967$' -test.v -test.timeout=20m)> "$P/qual-dense.txt" 2>&1;r=$?;echo "$r">"$P/qual-dense.exit";fi
rm -f "$B"
find /tmp/zs135-gocache -type f -size +1M -name '*-d' -mmin +1 -delete
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-967" GOGC=55 ZEROS3_967_RACE_SMALL=1 "$R" -test.run '^Test(BacklogSnapMemo967|DF93SnapshotRootMemo|DF93StatsSnapshotRoots)$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
rm -f "$R";exit "$r"
