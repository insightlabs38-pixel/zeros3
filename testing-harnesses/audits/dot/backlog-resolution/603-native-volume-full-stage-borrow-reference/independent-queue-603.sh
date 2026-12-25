#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/volumeborrow603-study";D=/tmp/zs-volumeborrow603-src;B=/tmp/zs-volumeborrow603.test
echo "unit=603 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogVolumeBorrow603$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=603 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
