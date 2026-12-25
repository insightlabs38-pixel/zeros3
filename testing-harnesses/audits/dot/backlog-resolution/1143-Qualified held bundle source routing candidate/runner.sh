#!/bin/bash
W="$1";G="$2";P="$W/bundlelookup1143-native";D="$W/fixture-tmp-1143/src";B="$W/fixture-tmp-1143/testbin"
export ZEROS3_BACKLOG_1140_ROOT="$W"; export GOTMPDIR="$W/fixture-tmp-1143/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1143_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$W/fixture-tmp-1143/runtime" GOGC=90 "$B" -test.run '^(TestBacklogBundleLookup1140|TestBacklogBundleLookup1143|TestBacklogBundleLookup1143Dense)$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";rm -f "$B";exit "$r"
