#!/bin/bash
W="$1";G="$2";P="$W/nsfuse972-study";D=/tmp/zs-nsfuse972-src;B=/tmp/zs-nsfuse972.test
export ZEROS3_BACKLOG_972_ROOT="$W" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
find /tmp/zs135-gocache -type f -size +2M -name '*-d' -mmin +5 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogNSFuse972$' -test.v -test.timeout=10m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
