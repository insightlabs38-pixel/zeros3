#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/historyself662-study";D=/tmp/zs-historyself662-src;B=/tmp/zs-historyself662.test
mkdir -p "$D";cp /tmp/zs-base159/zeros3.go "$D/zeros3.go";cp "$P/zeros3_backlog_historyself662_test.go" "$D/"
echo "unit=662 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_662_TS=/tmp/zs-ts528-corpus "$B" -test.run '^TestBacklogHistorySelfContained662$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=662 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
