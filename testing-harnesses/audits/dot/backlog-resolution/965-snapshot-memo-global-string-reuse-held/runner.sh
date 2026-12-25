#!/bin/bash
W="$1";G="$2";P="$W/snapmemo965-native"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_965_ROOT="$W"
r=0
for arm in stock cand;do
  D=/tmp/zs-snapmemo965-$arm; if [ "$arm" = cand ];then D=/tmp/zs-snapmemo965-src;fi; B=/tmp/zs-snapmemo965-$arm.test
  find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +3 -delete
  git hash-object "$D/zeros3.go">"$P/$arm-engine.txt"
  (cd "$D";go test -c -o "$B" *.go)> "$P/$arm-build.txt" 2>&1;r=$?;echo "$r">"$P/$arm-build.exit";if [ "$r" != 0 ];then break;fi
  for geom in sparse dense;do
    if [ "$geom" = dense ];then val=1;else val=;fi
    (cd "$D";TMPDIR="$W/fixture-tmp-965" GOGC=90 ZEROS3_965_DENSE="$val" "$B" -test.run '^TestBacklogSnapMemo965$' -test.v -test.timeout=20m)> "$P/$arm-$geom.txt" 2>&1;r=$?;echo "$r">"$P/$arm-$geom.exit";if [ "$r" != 0 ];then break;fi
  done
  rm -f "$B";if [ "$r" != 0 ];then break;fi
done
exit "$r"
