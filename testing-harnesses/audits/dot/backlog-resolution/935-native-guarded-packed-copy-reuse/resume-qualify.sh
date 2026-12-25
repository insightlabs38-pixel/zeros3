#!/bin/bash
W="$1";G="$2";P="$W/repsource935-native";D=/tmp/zs-repsource935-src;B=/tmp/zs-repsource935.test;R=/tmp/zs-repsource935-race.test;S=/tmp/zs-base167/zeros3.go
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_935_ROOT="$W"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +5 -delete
# Identity update and exact source replay already passed before the temporary ENOSPC link error.
test "$(cat "$P/identity-update.exit")" = 0 && test "$(cat "$P/exact-replay.exit")" = 0 || exit 1
r=0
# Only old disposable build-cache objects; run under the same native-stage lock.
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +2 -delete
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/qual-build.txt" 2>&1;r=$?;echo "$r">"$P/qual-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-935" GOGC=90 "$B" -test.run '^Test(BacklogRepSource935|DF45ProducerIdentity)$' -test.v -test.timeout=20m)> "$P/qual-panel.txt" 2>&1;r=$?;echo "$r">"$P/qual-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-935" GOGC=90 ZEROS3_935_AA=1 "$B" -test.run '^TestBacklogRepSource935$' -test.v -test.timeout=20m)> "$P/aa-panel.txt" 2>&1;r=$?;echo "$r">"$P/aa-panel.exit";fi
rm -f "$B"
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-935" GOGC=55 ZEROS3_935_RACE_SMALL=1 "$R" -test.run '^TestBacklogRepSource935$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
rm -f "$R";exit "$r"
