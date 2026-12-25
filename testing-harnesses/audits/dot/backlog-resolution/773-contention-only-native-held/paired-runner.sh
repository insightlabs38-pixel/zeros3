#!/bin/bash
W="$1";G="$2";P="$W/protqueue773-native";D=/tmp/zs-protqueue773-native;B=/tmp/zs-protqueue773.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_773_ROOT="$W"
(cd "$D";go test -c -o "$B" *.go)> "$P/paired-build.txt" 2>&1;r=$?;echo "$r">"$P/paired-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_773_PAIR=1 "$B" -test.run '^TestBacklogNativeProtQueue773$' -test.v -test.timeout=20m)> "$P/paired-panel.txt" 2>&1;r=$?;echo "$r">"$P/paired-panel.exit";fi
exit "$r"
