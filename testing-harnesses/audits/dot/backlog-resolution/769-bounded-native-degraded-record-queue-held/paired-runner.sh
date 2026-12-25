#!/bin/bash
W="$1";G="$2";P="$W/protqueue769-native";D=/tmp/zs-protqueue769-native;B=/tmp/zs-protqueue769.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_769_ROOT="$W"
(cd "$D";go test -c -o "$B" *.go)> "$P/paired-build.txt" 2>&1;r=$?;echo "$r">"$P/paired-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_769_PAIR=1 "$B" -test.run '^TestBacklogNativeProtQueue769$' -test.v -test.timeout=20m)> "$P/paired-panel.txt" 2>&1;r=$?;echo "$r">"$P/paired-panel.exit";fi
exit "$r"
