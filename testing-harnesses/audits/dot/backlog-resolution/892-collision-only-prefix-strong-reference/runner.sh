#!/bin/bash
W="$1";G="$2";P="$W/prefix892-study";D=/tmp/zs-prefix892-src;B=/tmp/zs-prefix892.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_892_ROOT="$W"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +5 -delete
(cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-892" GOGC=90 "$B" -test.run '^TestBacklogPrefix892$' -test.v -test.timeout=15m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
