#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/window554-candidate";D=/tmp/zs-window554-native;B=/tmp/zs-window554.test
echo "unit=554 exact_stock_receipt_start=$(date -u +%FT%TZ)"
cp "$W/window548-candidate/stock-panel.txt" "$P/stock-panel.txt"
cp "$W/window548-candidate/stock-panel.exit" "$P/stock-panel.exit"
sha256sum /tmp/zs-window548-stock.test > "$P/exact-stock-binary.sha256"
r=$(cat "$P/stock-panel.exit")
if [ "$r" = 0 ];then
 (cd "$D";go test -c -o "$B" *.go)> "$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit"
 if [ "$r" = 0 ];then
  (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=8m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit"
 fi
 if [ "$r" = 0 ];then
  git hash-object "$D/zeros3.go" > "$P/engine-hash.txt"
  diff -u --label a/zeros3.go --label b/zeros3.go /tmp/zs-base155/zeros3.go "$D/zeros3.go" > "$P/native.patch";test "$?" -lt 2||exit 1
  (cd /tmp/zs-base155;patch --dry-run --fuzz=0 -p1 < "$P/native.patch") > "$P/final-dry-replay.txt" 2>&1;r=$?;echo "$r">"$P/final-dry-replay.exit"
 fi
 if [ "$r" = 0 ];then
  (cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
 fi
 if [ "$r" = 0 ];then
  (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^(TestBacklogWindow548Exact|TestBacklogWindow548Golden|TestBacklogWindow554ActualRows|TestDF45ProducerIdentity)$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
 fi
 if [ "$r" = 0 ];then
  for f in stock-panel panel;do grep 'GOLDEN family=' "$P/$f.txt" | sed -E 's/.*GOLDEN/GOLDEN/;s/ total_cpu=.*//' | sort > "$P/$f.golden";done
  diff -u "$P/stock-panel.golden" "$P/panel.golden" > "$P/golden-diff.txt";r=$?;echo "$r">"$P/golden.exit"
 fi
 if [ "$r" = 0 ];then
  (cd "$D";go test -race -c -o /tmp/zs-window554-race.test *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit"
  if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-window554-race.test -test.run '^(TestBacklogWindow548Exact|TestBacklogWindow548Golden|TestBacklogWindow554ActualRows|TestDF45ProducerIdentity)$' -test.v -test.timeout=25m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
 fi
fi
echo "unit=554 terminal=$(date -u +%FT%TZ) stock=$(cat "$P/stock-panel.exit" 2>/dev/null) setup=$(cat "$P/setup-build.exit" 2>/dev/null) regen=$(cat "$P/identity-update.exit" 2>/dev/null) normal=$(cat "$P/panel.exit" 2>/dev/null) exact=$(cat "$P/golden.exit" 2>/dev/null) race=$(cat "$P/race-panel.exit" 2>/dev/null)"
