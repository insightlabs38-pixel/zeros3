#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/sealepochs639-study";D=/tmp/zs-sealepochs639-src;B=/tmp/zs-sealepochs639.test
echo "unit=639 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_639_GO="$2/../src" ZEROS3_BACKLOG_639_TS=/tmp/zs-ts528-corpus ZEROS3_BACKLOG_639_CLR="$W/clr112-corpus" "$B" -test.run '^TestBacklogSealReuse639$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=639 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
