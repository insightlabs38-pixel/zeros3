#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/protreduced504-study"; D=/tmp/zs-protreduced504-src;B=/tmp/zs-protreduced504.test
deadline=$((SECONDS+7200))
while ! grep -q '^unit=503 recovery_terminal=' "$W/independent-resume-501-503.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo '503 terminal receipt unavailable';exit 75;fi
 sleep 4
done
echo "unit=504 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^TestBacklogProtReduced504$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=504 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
