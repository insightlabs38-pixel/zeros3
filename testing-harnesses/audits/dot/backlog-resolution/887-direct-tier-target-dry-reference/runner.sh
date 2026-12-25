#!/bin/bash
W="$1";G="$2";P="$W/tiertarget887-study";D=/tmp/zs-tiertarget887-src;B=/tmp/zs-tiertarget887.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_887_ROOT="$W"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +5 -delete
(cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-887" GOGC=90 "$B" -test.run '^TestBacklogTierTargetsReference887$' -test.v -test.timeout=15m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
