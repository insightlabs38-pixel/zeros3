#!/bin/bash
W="$1";G="$2";P="$W/treestat751-native";D=/tmp/zs-treestat751-native;B=/tmp/zs-treestat751.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_751_ROOT="$W"
(cd "$D";go test -c -o "$B" *.go)> "$P/paired-build.txt" 2>&1;r=$?;echo "$r">"$P/paired-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogTreeStatPaired751$' -test.v -test.timeout=20m)> "$P/paired-panel.txt" 2>&1;r=$?;echo "$r">"$P/paired-panel.exit";fi
exit "$r"
