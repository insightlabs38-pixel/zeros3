#!/bin/bash
W="$1";G="$2";Q="$W/projsparse1191-native";D="$W/fixture-tmp-1191/src";B="$W/fixture-tmp-1191/testbin"
export GOTMPDIR="$W/fixture-tmp-1191/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1191_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$Q/prequal-engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$Q/prequal-build.txt" 2>&1;r=$?;echo "$r">"$Q/prequal-build.exit";test "$r" = 0 || exit "$r"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
mkdir -p /tmp/zs-runtime1191
(cd "$D";GOTMPDIR=/tmp/zs-runtime1191 TMPDIR=/tmp/zs-runtime1191 GOGC=90 ZEROS3_FB16_SCALE=1000000 "$B" -test.run '^(TestBacklogProjectionSparse1191|TestBacklogProjectionSparse1191Warm|TestFB16ProjectionRandomized|TestFB16ProjectionWireScale)$' -test.v -test.timeout=20m)> "$Q/prequal.txt" 2>&1;r=$?;echo "$r">"$Q/prequal.exit";rm -f "$B";exit "$r"
