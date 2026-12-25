#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+7200))
while ! grep -q '^unit=446 terminal=' "$W/independent-queue-446-retry2.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
P="$W/cacheequiv465-study";D=/tmp/zs-cacheequiv465-src;stem=/tmp/zs-cacheequiv465-final.test
echo "unit=465 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$stem" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" ZEROS3_CACHE465_RECEIPTS="$P" "$stem" -test.run '^TestBacklogCacheEquiv465$' -test.v -test.timeout=25m) >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=465 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
