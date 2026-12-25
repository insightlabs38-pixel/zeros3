#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+7200))
while ! grep -q '^unit=478 terminal=' "$W/independent-queue-478.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
P="$W/relrefs480-candidate";S=/tmp/zs-relrefs480-stock;D=/tmp/zs-relrefs480-native;B=/tmp/zs-relrefs480-native.test;SB=/tmp/zs-relrefs480-stock.test
echo "unit=480 stock_build_start=$(date -u +%FT%TZ)"
(cd "$S";go test -c -o "$SB" *.go) >"$P/stock-build.txt" 2>&1;r=$?;echo "$r">"$P/stock-build.exit"
if [ "$r" = 0 ];then (cd "$S";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$SB" -test.run '^TestBacklogRelRefs480$' -test.v -test.timeout=15m) >"$P/stock-panel.txt" 2>&1;r=$?;echo "$r">"$P/stock-panel.exit";fi
if [ "$r" = 0 ];then
 (cd "$D";go test -c -o "$B" *.go) >"$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit"
 if [ "$r" = 0 ];then
  (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=8m) >"$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit"
  if [ "$r" = 0 ];then
   git hash-object "$D/zeros3.go" >"$P/engine-hash.txt";diff -u --label a/zeros3.go --label b/zeros3.go "$W/base151/zeros3.go" "$D/zeros3.go" >"$P/native.patch";test "$?" -lt 2||exit 1
   (cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
   if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^(TestBacklogRelRefs480|TestDF45ProducerIdentity)$' -test.v -test.timeout=15m) >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
   if [ "$r" = 0 ];then
    (cd "$D";go test -race -c -o /tmp/zs-relrefs480-race.test *.go) >"$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit"
    if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-relrefs480-race.test -test.run '^(TestBacklogRelRefs480|TestDF45ProducerIdentity)$' -test.v -test.timeout=20m) >"$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
   fi
  fi
 fi
fi
echo "unit=480 terminal=$(date -u +%FT%TZ) stock=$(cat "$P/stock-panel.exit" 2>/dev/null) setup=$(cat "$P/setup-build.exit" 2>/dev/null) regen=$(cat "$P/identity-update.exit" 2>/dev/null) build=$(cat "$P/build.exit" 2>/dev/null) normal=$(cat "$P/panel.exit" 2>/dev/null) race=$(cat "$P/race-panel.exit" 2>/dev/null)"
