#!/bin/bash
W="$1";G="$2";P="$W/nsidentity974-study";D=/tmp/zs-nsidentity974-src;B=/tmp/zs-nsidentity974.test
export ZEROS3_BACKLOG_974_ROOT="$W" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
find /tmp/zs135-gocache -type f -size +2M -name '*-d' -mmin +5 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then
 for geom in repeated unique;do
  if [ "$geom" = unique ];then val=1;else val=;fi
  (cd "$D";GOGC=90 ZEROS3_974_UNIQUE="$val" "$B" -test.run '^TestBacklogNSIdentity974$' -test.v -test.timeout=10m)> "$P/$geom.txt" 2>&1;r=$?;echo "$r">"$P/$geom.exit";if [ "$r" != 0 ];then break;fi
 done
fi
rm -f "$B";exit "$r"
