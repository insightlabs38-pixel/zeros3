#!/bin/bash
W="$1";G="$2";P="$W/wholealias948-study";D=/tmp/zs-wholealias948-src;B=/tmp/zs-wholealias948.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_948_ROOT="$W"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +5 -delete
(cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-948" GOGC=90 "$B" -test.run '^TestBacklogWholeAlias948$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
