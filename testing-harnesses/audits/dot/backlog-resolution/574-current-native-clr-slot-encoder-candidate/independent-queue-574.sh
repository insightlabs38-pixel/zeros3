#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/clrslots574-candidate";D=/tmp/zs-clrslots574-native;S=/tmp/zs-clrslots574-stock;B=/tmp/zs-clrslots574.test
export ZEROS3_BACKLOG_574_ROOT="$W/clr112-corpus"
echo "unit=574 stock_start=$(date -u +%FT%TZ)"
(cd "$S";go test -c -o /tmp/zs-clrslots574-stock.test *.go)> "$P/stock-build.txt" 2>&1;r=$?;echo "$r">"$P/stock-build.exit"
if [ "$r" = 0 ];then (cd "$S";GOGC=90 /tmp/zs-clrslots574-stock.test -test.run '^Test(BacklogCLRSlots574|DF45ProducerIdentity)$' -test.v -test.timeout=15m)> "$P/stock-panel.txt" 2>&1;r=$?;echo "$r">"$P/stock-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" > "$P/engine-hash.txt";sha256sum "$D/zeros3.go" > "$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go /tmp/zs-base159/zeros3.go "$D/zeros3.go" > "$P/native.patch";test "$?" -lt 2||exit 1
 (cd /tmp/zs-base159;patch --dry-run --fuzz=0 -p1 < "$P/native.patch") > "$P/dry-replay.txt" 2>&1;r=$?;echo "$r">"$P/dry-replay.exit"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^Test(BacklogCLRSlots574|DF45ProducerIdentity)$' -test.v -test.timeout=15m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
if [ "$r" = 0 ];then
 for f in stock-panel panel;do grep 'GOLDEN name=' "$P/$f.txt" | sed -E 's/.*GOLDEN/GOLDEN/' | sort > "$P/$f.golden";done
 diff -u "$P/stock-panel.golden" "$P/panel.golden" > "$P/golden-diff.txt";r=$?;echo "$r">"$P/golden.exit"
fi
if [ "$r" = 0 ];then
 # Rebuild race from this one candidate only; separate cache chosen by Go.
 (cd "$D";go test -race -c -o /tmp/zs-clrslots574-race.test *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit"
 if [ "$r" = 0 ];then (cd "$D";GOGC=90 /tmp/zs-clrslots574-race.test -test.run '^TestBacklogCLRSlots574$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
fi
echo "unit=574 terminal=$(date -u +%FT%TZ) status=$r"
