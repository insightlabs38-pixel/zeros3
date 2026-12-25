#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/targetindex514-study";D=/tmp/zs-targetindex514-src;B=/tmp/zs-targetindex514.test
deadline=$((SECONDS+7200))
while ! grep -q '^unit=515 terminal=' "$W/independent-queue-515.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo '515 terminal receipt unavailable';exit 75;fi
 sleep 4
done
echo "unit=514-retry build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^TestBacklogTargetIndex514$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=514-retry terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
