#!/bin/bash
W="$1";G="$2";P="$W/lifegrain976-study";D=/tmp/zs-lifegrain976-src;B=/tmp/zs-lifegrain976.test
export ZEROS3_BACKLOG_976_ROOT="$W" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
find /tmp/zs135-gocache -type f -size +1M -name '*-d' -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-976" GOGC=90 "$B" -test.run '^TestBacklogLifeGrain976$' -test.v -test.timeout=10m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
