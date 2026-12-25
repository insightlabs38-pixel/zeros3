#!/bin/bash
W="$1";G="$2";Q="$W/groupseek1175-native";D="$W/fixture-tmp-1175/src";B="$W/fixture-tmp-1175/testbin"
export GOTMPDIR="$W/fixture-tmp-1175/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1175_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$Q/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$Q/build.txt" 2>&1;r=$?;echo "$r">"$Q/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";GOTMPDIR="$W/fixture-tmp-1175/runtime" TMPDIR="$W/fixture-tmp-1175/runtime" GOGC=90 "$B" -test.run '^TestBacklogGroupSeek1175$' -test.v -test.timeout=20m)> "$Q/panel.txt" 2>&1;r=$?;echo "$r">"$Q/panel.exit";rm -f "$B";exit "$r"
