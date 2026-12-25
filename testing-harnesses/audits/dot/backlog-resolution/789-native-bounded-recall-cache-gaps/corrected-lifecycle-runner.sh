#!/bin/bash
W="$1";G="$2";P="$W/recallgaps789-native";D=/tmp/zs-recallgaps789-native;B=/tmp/zs-recallgaps789.test;R=/tmp/zs-recallgaps789-race.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_789_ROOT="$W"
set -u
test "$(git hash-object "$D/zeros3.go")" = "$(cat "$P/engine-git.txt")" || exit 1
cp "$D/zeros3_backlog_recall_lifecycle789_test.go" "$P/initial-lifecycle-test.txt"
cp "$P/zeros3_backlog_recall_lifecycle789_test.go" "$D/"
(cd "$D";go test -c -o "$B" *.go)> "$P/lifecycle-build.txt" 2>&1;r=$?;echo "$r">"$P/lifecycle-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogNativeRecallLifecycle789$' -test.v -test.timeout=20m)> "$P/lifecycle-panel.txt" 2>&1;r=$?;echo "$r">"$P/lifecycle-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/corrected-race-build.txt" 2>&1;r=$?;echo "$r">"$P/corrected-race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=55 ZEROS3_789_RACE_SMALL=1 "$R" -test.run '^TestBacklogNativeRecallLifecycle789$' -test.v -test.timeout=20m)> "$P/corrected-race-panel.txt" 2>&1;r=$?;echo "$r">"$P/corrected-race-panel.exit";fi
echo "unit=789 corrected lifecycle terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
