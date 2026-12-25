#!/bin/bash
W="$1";G="$2";P="$W/family771-study";D=/tmp/zs-family771-src;B=/tmp/zs-family771.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_771_ROOT="$W"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogTrainingFamilyAlias771$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=771 terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
