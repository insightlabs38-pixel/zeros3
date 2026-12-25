#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_640_TS=/tmp/zs-ts528-corpus
P="$W/volrope640-candidate";D=/tmp/zs-volrope640-native;B=/tmp/zs-volrope640.test;S=/tmp/zs-volrope640-stock
echo "unit=640 start=$(date -u +%FT%TZ)"
(cd "$S";go test -c -o /tmp/zs-volrope640-stock.test *.go)> "$P/stock-build.txt" 2>&1;r=$?;echo "$r">"$P/stock-build.exit"
if [ "$r" = 0 ]; then (cd "$S";GOGC=90 /tmp/zs-volrope640-stock.test -test.run '^TestBacklogVolumePendingLeaves640$' -test.v -test.timeout=20m)> "$P/stock-panel.txt" 2>&1;r=$?;echo "$r">"$P/stock-panel.exit";fi
if [ "$r" = 0 ]; then (cd "$D";go test -c -o "$B" *.go)> "$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" > "$P/engine-git.txt";sha256sum "$D/zeros3.go" > "$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go /tmp/zs-base159/zeros3.go "$D/zeros3.go" > "$P/native.patch";test "$?" -lt 2||exit 1
 (cd /tmp/zs-base159;patch --dry-run --fuzz=0 -p1 < "$P/native.patch")> "$P/dry-replay.txt" 2>&1;r=$?;echo "$r">"$P/dry-replay.exit"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^Test(BacklogVolumePendingLeaves640|BacklogNativePendingLeafEquivalence640|DF45ProducerIdentity)$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
if [ "$r" = 0 ];then
 grep 'native_exact bs=' "$P/stock-panel.txt" | sed 's/^.*native_exact /native_exact /' >"$P/stock-panel.golden";grep 'native_exact bs=' "$P/panel.txt" | sed 's/^.*native_exact /native_exact /' >"$P/panel.golden";diff -u "$P/stock-panel.golden" "$P/panel.golden" >"$P/exact-comparison.txt";r=$?;echo "$r">"$P/exact-comparison.exit"
fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o /tmp/zs-volrope640-race.test *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 /tmp/zs-volrope640-race.test -test.run '^TestBacklogVolumePendingLeaves640$/^4096-random-12000$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
echo "unit=640 terminal=$(date -u +%FT%TZ) status=$r"
