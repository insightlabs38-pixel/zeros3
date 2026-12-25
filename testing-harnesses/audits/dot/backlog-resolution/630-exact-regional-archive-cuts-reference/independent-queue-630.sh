#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/archivehybrid630-study";D=/tmp/zs-archivehybrid630-src;B=/tmp/zs-archivehybrid630.test
echo "unit=630 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_630_TS=/tmp/zs-ts528-corpus ZEROS3_BACKLOG_630_SQLITE=/tmp/zs-sqlite445-corpus ZEROS3_BACKLOG_630_TENSORS=/tmp/zs-qwen572 "$B" -test.run '^TestBacklogArchiveHybrid630$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=630 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
