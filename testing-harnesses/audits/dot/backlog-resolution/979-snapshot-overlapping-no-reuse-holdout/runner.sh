#!/bin/bash
W="$1";G="$2";P="$W/snapoverlap979-study";D=/tmp/zs-snapoverlap979-src;B="$W/fixture-tmp-979/run979.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_979_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go" >"$P/engine-git.txt"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-979" GOGC=90 ZEROS3_979_DIRECT_COST=1 ZEROS3_979_DENSE=1 "$B" -test.run '^TestBacklogSnapOverlap979$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
