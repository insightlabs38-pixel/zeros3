#!/bin/bash
W="$1";G="$2"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
for unit in 730 731;do
 if [ "$unit" = 730 ];then D=/tmp/zs-pagedtree730-src;P="$W/pagedtree730-study";T='^TestBacklogNativePagedTree730$'; export ZEROS3_BACKLOG_730_ROOT="$W"
 else D=/tmp/zs-slide731-src;P="$W/slide731-study";T='^TestBacklogNativeSlide731$';export ZEROS3_BACKLOG_731_ROOT="$W";fi
 B=/tmp/zs-unit"$unit".test
 (cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
 if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run "$T" -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
 echo "unit=$unit terminal=$(date -u +%FT%TZ) r=$r";rm -f "$B"
done
