#!/bin/bash
W="$1";G="$2";Q="$W/maskedcursor1177-native";D="$W/fixture-tmp-1177/src";B="$W/fixture-tmp-1177/testbin"
export GOTMPDIR="$W/fixture-tmp-1177/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1177_ROOT="$W" ZEROS3_BACKLOG_1177_VARIANT=candidate
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
git hash-object "$D/zeros3.go">"$Q/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$Q/build.txt" 2>&1;r=$?;echo "$r">"$Q/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";GOTMPDIR="$W/fixture-tmp-1177/runtime" TMPDIR="$W/fixture-tmp-1177/runtime" GOGC=90 "$B" -test.run '^TestBacklogMaskedCursor1177(Direct|Native)$' -test.v -test.timeout=20m)> "$Q/panel.txt" 2>&1;r=$?;echo "$r">"$Q/panel.exit";rm -f "$B";exit "$r"
