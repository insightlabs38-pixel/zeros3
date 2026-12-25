#!/bin/bash
W="$1";G="$2";P="$W/sqliteprefix800-native";D=/tmp/zs-sqliteprefix800-native;B=/tmp/zs-sqliteprefix800.test;R=/tmp/zs-sqliteprefix800-race.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
test "$(cat "$P/exact-replay.exit")" = 0 && test "$(cat "$P/identity-update.exit")" = 0 && test "$(git hash-object "$D/zeros3.go")" = "$(cat "$P/engine-git.txt")" && test -f "$P/race-panel.exit" || exit 2
for f in build panel race-build race-panel;do for x in txt exit;do cp "$P/$f.$x" "$P/$f-first-fixture.$x";done;done
cp "$P/zeros3_backlog_sqliteprefix800_test.go" "$D/"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^Test(BacklogSQLitePrefix800|DF45ProducerIdentity)$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=55 ZEROS3_800_RACE_SMALL=1 "$R" -test.run '^TestBacklogSQLitePrefix800$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
exit "$r"
