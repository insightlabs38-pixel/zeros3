#!/bin/bash
W="$1";G="$2";P="$W/markmem1000-study";D=/tmp/zs-markmem1000-src;B="$W/fixture-tmp-1000/run.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1000_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go" > "$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
for mode in small history medium long;do (cd "$D";TMPDIR="$W/fixture-tmp-1000" GOGC=90 ZEROS3_1000_MODE="$mode" "$B" -test.run '^TestBacklogMarkMem1000$' -test.v -test.timeout=20m)> "$P/$mode.txt" 2>&1;r=$?;echo "$r">"$P/$mode.exit";test "$r" = 0 || exit "$r";done
rm -f "$B"
