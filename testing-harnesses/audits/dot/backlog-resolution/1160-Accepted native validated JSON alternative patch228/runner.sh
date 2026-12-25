#!/bin/bash
W="$1";G="$2";Q="$W/streamjson1160-native";D="$W/fixture-tmp-1160/src";B="$W/fixture-tmp-1160/testbin"
export GOTMPDIR="$W/fixture-tmp-1160/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1160_ROOT="$W" ZEROS3_BACKLOG_1129_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$Q/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$Q/build.txt" 2>&1;r=$?;echo "$r">"$Q/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$W/fixture-tmp-1160/runtime" GOGC=90 "$B" -test.run '^(TestBacklogStreamJSON1160(Pair|Random|Native|UnchangedPaths)|TestBacklogStreamSeries1129)$' -test.v -test.timeout=20m)> "$Q/panel.txt" 2>&1;r=$?;echo "$r">"$Q/panel.exit";rm -f "$B";exit "$r"
