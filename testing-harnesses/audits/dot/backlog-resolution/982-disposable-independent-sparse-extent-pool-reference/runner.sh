#!/bin/bash
W="$1";G="$2";P="$W/extentpool982-study";D=/tmp/zs-extentpool982-src;B=/tmp/zs-extentpool982.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_982_ROOT="$W"
(cd "$D";go test -c -o "$B" extentpool982_test.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-982" GOGC=90 "$B" -test.run '^TestExtentPool982$' -test.v -test.timeout=10m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
