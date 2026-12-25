#!/bin/bash
W="$1";G="$2";P="$W/graphstartup955-study";D=/tmp/zs-graphstartup955-src;B=/tmp/zs-graphstartup955.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_955_ROOT="$W"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +5 -delete
(cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-955" GOGC=90 "$B" -test.run '^TestBacklogGraphStartup955$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
