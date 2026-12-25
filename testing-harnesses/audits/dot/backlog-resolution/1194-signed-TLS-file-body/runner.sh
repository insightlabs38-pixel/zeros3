#!/bin/bash
W="$1";G="$2";Q="$W/uploadfile1194-study";D="$W/fixture-tmp-1194/src";B="$W/fixture-tmp-1194/testbin"
export GOTMPDIR="$W/fixture-tmp-1194/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1194_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$Q/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$Q/build.txt" 2>&1;r=$?;echo "$r">"$Q/build.exit";test "$r" = 0 || exit "$r"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
mkdir -p /tmp/zs-runtime1194
df -h /tmp/zs-runtime1194 > "$Q/runtime-filesystem.txt"
(cd "$D";GOTMPDIR=/tmp/zs-runtime1194 TMPDIR=/tmp/zs-runtime1194 GOGC=90 "$B" -test.run '^TestBacklogUploadFile1194$' -test.v -test.timeout=20m)> "$Q/panel.txt" 2>&1;r=$?;echo "$r">"$Q/panel.exit";rm -f "$B";exit "$r"
