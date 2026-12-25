#!/bin/bash
W="$1";G="$2";P="$W/streamcompose1133-study";D="$W/fixture-tmp-1133/src";B="$W/fixture-tmp-1133/testbin"
export GOTMPDIR="$W/fixture-tmp-1133/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1133_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR=/tmp GOGC=90 "$B" -test.run '^TestBacklogStreamCompose1133$' -test.v -test.timeout=15m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";rm -f "$B";exit "$r"
