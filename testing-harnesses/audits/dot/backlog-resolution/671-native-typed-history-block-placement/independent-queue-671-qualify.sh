#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_668_ROOT="$W"
P="$W/historyblock671-native";D=/tmp/zs-historyblock671-native;B=/tmp/zs-historyblock671.test;R=/tmp/zs-historyblock671-race.test
PARENT=/tmp/zs-history668v2-native/zeros3.go
test "$(git hash-object "$PARENT")" = f19f0948f8869e910eaf61e02fb9d8703dbfeafa||exit 1
cp /tmp/zs-history668v2-native/zeros3_backlog_identity_test.go "$D/"
(cd "$D";go test -c -o "$B" *.go) >"$P/identity-build.txt" 2>&1;r=$?;echo "$r">"$P/identity-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" > "$P/engine-git.txt";sha256sum "$D/zeros3.go" > "$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go "$PARENT" "$D/zeros3.go" > "$P/native.patch";test "$?" -lt 2||exit 1
 replay=$(mktemp -d /tmp/zs671-replay-XXXX);cp "$PARENT" "$replay/zeros3.go"
 (cd "$replay";patch --fuzz=0 -p1 < "$P/native.patch" && cmp zeros3.go "$D/zeros3.go" && git hash-object zeros3.go && sha256sum zeros3.go)> "$P/exact-replay.txt" 2>&1;r=$?;echo "$r">"$P/exact-replay.exit";rm -f "$replay/zeros3.go";rmdir "$replay"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/final-build.txt" 2>&1;r=$?;echo "$r">"$P/final-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^Test(BacklogNativeTypedHistoryPlacement671|BacklogHistoryCarrierPagedScale668|BacklogNativeHistoryCarrier668|BacklogHistoryCarrierCLI668|BacklogEmptyHistoryCarrier668|DF45ProducerIdentity)$' -test.v -test.timeout=20m)> "$P/final-panel.txt" 2>&1;r=$?;echo "$r">"$P/final-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$R" -test.run '^Test(BacklogNativeTypedHistoryPlacement671|BacklogNativeHistoryCarrier668)$' -test.v -test.timeout=25m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
echo "unit=671 qualification terminal=$(date -u +%FT%TZ) r=$r"
exit "$r"
