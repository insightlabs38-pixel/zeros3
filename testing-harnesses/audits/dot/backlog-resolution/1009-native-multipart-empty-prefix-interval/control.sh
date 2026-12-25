#!/bin/bash
W="$1";G="$2";P="$W/mpprefix1009-native";D=/tmp/zs-mpprefix1009-control;B="$W/fixture-tmp-1009/control.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)>"$P/control-build.txt" 2>&1;r=$?;echo "$r">"$P/control-build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$W/fixture-tmp-1009" GOGC=90 "$B" -test.run '^TestBacklogMPPrefix1009Controls$' -test.v -test.timeout=20m)>"$P/control.txt" 2>&1;r=$?;echo "$r">"$P/control.exit";rm -f "$B";exit "$r"
