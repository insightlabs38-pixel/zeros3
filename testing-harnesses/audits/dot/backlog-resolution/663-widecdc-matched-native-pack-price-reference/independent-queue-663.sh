#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/widecdcprice663-study";D=/tmp/zs-widecdcprice663-src;B=/tmp/zs-widecdcprice663.test
mkdir -p "$D";cp /tmp/zs-base159/zeros3.go "$D/zeros3.go";cp "$P/zeros3_backlog_widecdcprice663_test.go" "$D/"
echo "unit=663 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_663_ROOT="$W" ZEROS3_BACKLOG_663_TS=/tmp/zs-ts528-corpus ZEROS3_BACKLOG_663_SQL=/tmp/zs-sqlite445-corpus "$B" -test.run '^TestBacklogWideCDCPackPrice663$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=663 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
