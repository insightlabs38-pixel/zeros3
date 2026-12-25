#!/bin/bash
W="$1";G="$2";P="$W/streammark1149-native";D="$W/fixture-tmp-1149/src";B="$W/fixture-tmp-1149/testbin"
export GOTMPDIR="$W/fixture-tmp-1149/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1149_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$W/fixture-tmp-1149/runtime" GOGC=90 "$B" -test.run '^(TestBacklogStreamMark1149Native|TestBacklogStreamMark1149Controlled)$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";rm -f "$B";exit "$r"
