#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/bitdistance584-study";D=/tmp/zs-bitdistance584-src;B=/tmp/zs-bitdistance584.test
echo "unit=584 build_start=$(date -u +%FT%TZ)"
if [ "$(cat "$P/acquisition.exit" 2>/dev/null)" != 0 ];then echo "native corpus unavailable";exit 1;fi
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogBitDistance584$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=584 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
