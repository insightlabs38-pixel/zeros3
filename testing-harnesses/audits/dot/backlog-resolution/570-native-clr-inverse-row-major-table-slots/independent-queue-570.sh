#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/clrdecode570-study";D=/tmp/zs-clrdecode570-src;B=/tmp/zs-clrdecode570.test
echo "unit=570 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_570_ROOT="$W/clr112-corpus" "$B" -test.run '^TestBacklogCLRDecode570$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=570 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
