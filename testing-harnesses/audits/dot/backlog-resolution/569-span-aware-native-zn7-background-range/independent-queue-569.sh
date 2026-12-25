#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/zn7adaptive569-study";D=/tmp/zs-zn7adaptive569-src;B=/tmp/zs-zn7adaptive569.test
echo "unit=569 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_556_ROOT=/tmp/zs289-corpus "$B" -test.run '^TestBacklogZN7Background569$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=569 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
