#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/shortlist561-candidate";D=/tmp/zs-shortlist561-native;B=/tmp/zs-shortlist561.test
echo "unit=561 stock_build_start=$(date -u +%FT%TZ)"
(cd /tmp/zs-shortlist561-stock;go test -c -o /tmp/zs-shortlist561-stock.test *.go)> "$P/stock-build.txt" 2>&1;r=$?;echo "$r">"$P/stock-build.exit"
if [ "$r" = 0 ];then (cd /tmp/zs-shortlist561-stock;GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-shortlist561-stock.test -test.run '^TestBacklogShortlist561(Golden|Small)$' -test.v -test.timeout=20m)> "$P/stock-panel.txt" 2>&1;r=$?;echo "$r">"$P/stock-panel.exit";fi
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
  (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^(TestBacklogShortlist561Exact|TestBacklogShortlist561Golden|TestBacklogShortlist561Small|TestDF45ProducerIdentity)$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
 fi
 if [ "$r" = 0 ];then
  for f in stock-panel panel;do grep 'GOLDEN small=' "$P/$f.txt" | sed -E 's/.*GOLDEN/GOLDEN/;s/ total_cpu=.*//' | sort > "$P/$f.golden";done
  diff -u "$P/stock-panel.golden" "$P/panel.golden" > "$P/golden-diff.txt";r=$?;echo "$r">"$P/golden.exit"
 fi
 if [ "$r" = 0 ];then
  for arm in stock candidate;do
   if [ "$arm" = stock ];then dd=/tmp/zs-shortlist561-stock;bb=/tmp/zs-shortlist561-stock.test;else dd="$D";bb="$B";fi
   (cd "$dd";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" ZEROS3_BACKLOG_PACKSMALL=1 "$bb" -test.run '^TestBacklogShortlist561Small$' -test.v -test.timeout=15m)> "$P/packsmall-$arm.txt" 2>&1;r=$?;echo "$r">"$P/packsmall-$arm.exit"
   if [ "$r" != 0 ];then break;fi
   grep 'GOLDEN small=' "$P/packsmall-$arm.txt"|sed -E 's/.*GOLDEN/GOLDEN/'|sort > "$P/packsmall-$arm.golden"
  done
  if [ "$r" = 0 ];then diff -u "$P/packsmall-stock.golden" "$P/packsmall-candidate.golden" > "$P/packsmall-golden-diff.txt";r=$?;echo "$r">"$P/packsmall-golden.exit";fi
 fi
 if [ "$r" = 0 ];then
  (cd "$D";go test -race -c -o /tmp/zs-shortlist561-race.test *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit"
  if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-shortlist561-race.test -test.run '^(TestBacklogShortlist561Exact|TestBacklogShortlist561Small|TestDF45ProducerIdentity)$' -test.v -test.timeout=25m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
 fi
fi
echo "unit=561 terminal=$(date -u +%FT%TZ) stock=$(cat "$P/stock-panel.exit" 2>/dev/null) setup=$(cat "$P/setup-build.exit" 2>/dev/null) regen=$(cat "$P/identity-update.exit" 2>/dev/null) normal=$(cat "$P/panel.exit" 2>/dev/null) exact=$(cat "$P/golden.exit" 2>/dev/null) race=$(cat "$P/race-panel.exit" 2>/dev/null)"
