#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/sealstable579-study";D=/tmp/zs-sealstable579-src;B=/tmp/zs-sealstable579.test
echo "unit=579 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_579_GO="$2/../src" ZEROS3_BACKLOG_579_TS=/tmp/zs-ts528-corpus ZEROS3_BACKLOG_579_CLR="$W/clr112-corpus" "$B" -test.run '^TestBacklogSealReuse579$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=579 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
