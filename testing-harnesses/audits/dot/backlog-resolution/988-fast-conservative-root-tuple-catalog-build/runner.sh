#!/bin/bash
W="$1";G="$2";P="$W/snaptuple988-study";D=/tmp/zs-snaptuple988-src;B=/tmp/zs-snaptuple988.test
export ZEROS3_BACKLOG_988_ROOT="$W" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
find /tmp/zs135-gocache -type f -size +1M -name '*-d' -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then
 for geom in sparse dense;do
  if [ "$geom" = dense ];then val=1;else val=;fi
  (cd "$D";TMPDIR="$W/fixture-tmp-988" GOGC=90 ZEROS3_988_DENSE="$val" "$B" -test.run '^TestBacklogSnapTupleBuild988$' -test.v -test.timeout=10m)> "$P/$geom.txt" 2>&1;r=$?;echo "$r">"$P/$geom.exit";if [ "$r" != 0 ];then break;fi
 done
fi
rm -f "$B";exit "$r"
