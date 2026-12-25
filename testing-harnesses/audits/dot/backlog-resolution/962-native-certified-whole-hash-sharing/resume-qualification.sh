#!/bin/bash
W="$1";G="$2";P="$W/wholealias962-native";D=/tmp/zs-wholealias962-src;B=/tmp/zs-wholealias962.test;R=/tmp/zs-wholealias962-race.test;S=/tmp/zs-base171/zeros3.go
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_962_ROOT="$W"
# Prior owner identity and exact patch replay already succeeded.
# Only remove stale derived Go cache entries, not source, fixtures, or receipts.
find /tmp/zs135-gocache -type f -name '*-d' -size +2M -mmin +5 -delete
df -h /tmp >"$P/retry-space.txt"
(cd "$D";go test -c -o "$B" *.go)> "$P/qual-build.txt" 2>&1;r=$?;echo "$r">"$P/qual-build.exit"
tests='^Test(BacklogWholeAlias962|BacklogWholeCert962|DF45ProducerIdentity|DF87WholePlanCoversEveryReference|DF87WholeLogicalDamageEqualsIncumbent|DF87WholeDamageAfterScanEqualsIncumbent|DF88WholeDamageBetweenReads|DF88WholeWindowsEqualOnePlan)$'
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-962" GOGC=90 "$B" -test.run "$tests" -test.v -test.timeout=20m)> "$P/qual-panel.txt" 2>&1;r=$?;echo "$r">"$P/qual-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-962" GOGC=90 ZEROS3_MAINT_WORKERS=1 "$B" -test.run '^Test(BacklogWholeAlias962|BacklogWholeCert962)$' -test.v -test.timeout=20m)> "$P/serial-panel.txt" 2>&1;r=$?;echo "$r">"$P/serial-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-962" GOGC=90 ZEROS3_962_AA=1 "$B" -test.run '^TestBacklogWholeAlias962$' -test.v -test.timeout=20m)> "$P/aa-panel.txt" 2>&1;r=$?;echo "$r">"$P/aa-panel.exit";fi
rm -f "$B"
find /tmp/zs135-gocache -type f -size +2M -name '*-d' -mmin +2 -delete
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-962" GOGC=55 ZEROS3_962_RACE_SMALL=1 "$R" -test.run '^Test(BacklogWholeAlias962|BacklogWholeCert962|DF87WholePlanCoversEveryReference|DF87WholeLogicalDamageEqualsIncumbent|DF87WholeDamageAfterScanEqualsIncumbent|DF88WholeDamageBetweenReads|DF88WholeWindowsEqualOnePlan)$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
rm -f "$R";exit "$r"
