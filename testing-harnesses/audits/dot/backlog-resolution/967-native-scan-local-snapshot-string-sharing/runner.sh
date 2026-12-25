#!/bin/bash
W="$1";G="$2";P="$W/snaplocal967-native"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_967_ROOT="$W"
r=0
for arm in stock cand;do
  D=/tmp/zs-snaplocal967-$arm; if [ "$arm" = cand ];then D=/tmp/zs-snaplocal967-src;fi; B=/tmp/zs-snaplocal967-$arm.test
  find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +3 -delete
  git hash-object "$D/zeros3.go">"$P/$arm-engine.txt"
  (cd "$D";go test -c -o "$B" *.go)> "$P/$arm-build.txt" 2>&1;r=$?;echo "$r">"$P/$arm-build.exit";if [ "$r" != 0 ];then break;fi
done
if [ "$r" = 0 ];then
 for geom in sparse dense;do
  if [ "$geom" = dense ];then val=1;else val=;fi
  for pair in 0 1;do
   if [ "$pair" = 0 ];then arms="stock cand";else arms="cand stock";fi
   for arm in $arms;do
    D=/tmp/zs-snaplocal967-$arm; if [ "$arm" = cand ];then D=/tmp/zs-snaplocal967-src;fi
    B=/tmp/zs-snaplocal967-$arm.test
    (cd "$D";TMPDIR="$W/fixture-tmp-967" GOGC=90 ZEROS3_967_DENSE="$val" "$B" -test.run '^TestBacklogSnapMemo967$' -test.v -test.timeout=20m)> "$P/$arm-$geom-$pair.txt" 2>&1;r=$?;echo "$r">"$P/$arm-$geom-$pair.exit";if [ "$r" != 0 ];then break 3;fi
   done
  done
 done
fi
rm -f /tmp/zs-snaplocal967-stock.test /tmp/zs-snaplocal967-cand.test
exit "$r"
