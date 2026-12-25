#!/bin/bash
W="$1";G="$2";P="$W/pcgjump999-native";D=/tmp/zs-pcgjump999-qual;B="$W/fixture-tmp-999/bulk.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)>"$P/bulk-build.txt" 2>&1;r=$?;echo "$r">"$P/bulk-build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$W/fixture-tmp-999" GOGC=90 "$B" -test.run '^TestBacklogPCGBulk999$' -test.v -test.timeout=20m)>"$P/bulk.txt" 2>&1;r=$?;echo "$r">"$P/bulk.exit";rm -f "$B";exit "$r"
