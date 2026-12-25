#!/bin/bash
W="$1";G="$2";Q="$W/clrmask1186-study";D="$W/fixture-tmp-1186/src";B="$W/fixture-tmp-1186/testbin"
export GOTMPDIR="$W/fixture-tmp-1186/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1186_ROOT="$W/clr112-corpus"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$Q/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$Q/build.txt" 2>&1;r=$?;echo "$r">"$Q/build.exit";test "$r" = 0 || exit "$r"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
mkdir -p /tmp/zs-runtime1186
df -h /tmp/zs-runtime1186 > "$Q/runtime-filesystem.txt"
(cd "$D";GOTMPDIR=/tmp/zs-runtime1186 TMPDIR=/tmp/zs-runtime1186 GOGC=90 "$B" -test.run '^TestBacklogCLRMask1186$' -test.v -test.timeout=20m)> "$Q/panel.txt" 2>&1;r=$?;echo "$r">"$Q/panel.exit";rm -f "$B";exit "$r"
