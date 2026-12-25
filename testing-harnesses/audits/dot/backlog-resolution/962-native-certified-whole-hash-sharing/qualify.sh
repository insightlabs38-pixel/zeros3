#!/bin/bash
W="$1";G="$2";P="$W/wholealias962-native";D=/tmp/zs-wholealias962-src;B=/tmp/zs-wholealias962.test;R=/tmp/zs-wholealias962-race.test;S=/tmp/zs-base171/zeros3.go
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_962_ROOT="$W"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +5 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" >"$P/engine-git.txt";sha256sum "$D/zeros3.go" >"$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go "$S" "$D/zeros3.go" >"$P/native.patch";test "$?" -lt 2||exit 1
 replay=$(mktemp -d /tmp/zs962-replay-XXXX);cp "$S" "$replay/zeros3.go"
 (cd "$replay";patch --fuzz=0 -p1 < "$P/native.patch" && cmp zeros3.go "$D/zeros3.go" && git hash-object zeros3.go && sha256sum zeros3.go)> "$P/exact-replay.txt" 2>&1;r=$?;echo "$r">"$P/exact-replay.exit";rm -f "$replay/zeros3.go";rmdir "$replay"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/qual-build.txt" 2>&1;r=$?;echo "$r">"$P/qual-build.exit";fi
tests='^Test(BacklogWholeAlias962|BacklogWholeCert962|DF45ProducerIdentity|DF87WholePlanCoversEveryReference|DF87WholeLogicalDamageEqualsIncumbent|DF87WholeDamageAfterScanEqualsIncumbent|DF88WholeDamageBetweenReads|DF88WholeWindowsEqualOnePlan)$'
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-962" GOGC=90 "$B" -test.run "$tests" -test.v -test.timeout=20m)> "$P/qual-panel.txt" 2>&1;r=$?;echo "$r">"$P/qual-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-962" GOGC=90 ZEROS3_MAINT_WORKERS=1 "$B" -test.run '^Test(BacklogWholeAlias962|BacklogWholeCert962)$' -test.v -test.timeout=20m)> "$P/serial-panel.txt" 2>&1;r=$?;echo "$r">"$P/serial-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-962" GOGC=90 ZEROS3_962_AA=1 "$B" -test.run '^TestBacklogWholeAlias962$' -test.v -test.timeout=20m)> "$P/aa-panel.txt" 2>&1;r=$?;echo "$r">"$P/aa-panel.exit";fi
rm -f "$B"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +2 -delete
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-962" GOGC=55 ZEROS3_962_RACE_SMALL=1 "$R" -test.run '^Test(BacklogWholeAlias962|BacklogWholeCert962|DF87WholePlanCoversEveryReference|DF87WholeLogicalDamageEqualsIncumbent|DF87WholeDamageAfterScanEqualsIncumbent|DF88WholeDamageBetweenReads|DF88WholeWindowsEqualOnePlan)$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
rm -f "$R";exit "$r"
