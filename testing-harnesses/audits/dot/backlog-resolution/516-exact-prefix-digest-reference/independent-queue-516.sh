#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/prefixproof516-study";D=/tmp/zs-prefixproof516-src;B=/tmp/zs-prefixproof516.test
deadline=$((SECONDS+7200))
while ! grep -q '^unit=514-retry terminal=' "$W/independent-queue-514-retry.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo '514 retry terminal receipt unavailable';exit 75;fi
 sleep 4
done
echo "unit=516 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^TestPrefixProof516$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=516 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
