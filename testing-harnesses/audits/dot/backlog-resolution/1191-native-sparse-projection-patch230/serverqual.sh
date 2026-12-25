#!/bin/bash
W="$1";G="$2";Q="$W/projsparse1191-native";D="$W/fixture-tmp-1191/src";B="$W/fixture-tmp-1191/server-bin"
export GOTMPDIR="$W/fixture-tmp-1191/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1191_ROOT="$W"
# Existing identity qualifier completed or the same candidate source was preserved; do not rewrite it here.
test "$(cat "$Q/identity.exit" 2>/dev/null)" = 0 || exit 74
cp "$Q/zeros3_backlog_projsparse1191_server_test.go" "$D/"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)> "$Q/server-build.txt" 2>&1;r=$?;echo "$r">"$Q/server-build.exit";test "$r" = 0 || exit "$r"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
(cd "$D";GOTMPDIR=/tmp/zs-runtime1191 TMPDIR=/tmp/zs-runtime1191 GOGC=90 "$B" -test.run '^TestBacklogProjectionSparse1191Server$' -test.v -test.timeout=10m)> "$Q/server.txt" 2>&1;r=$?;echo "$r">"$Q/server.exit";rm -f "$B";exit "$r"
