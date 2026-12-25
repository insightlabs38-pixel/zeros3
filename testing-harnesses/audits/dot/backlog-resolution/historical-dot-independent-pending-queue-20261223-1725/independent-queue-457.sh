#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+7200))
while ! grep -q '^unit=456 terminal=' "$W/independent-queue-456.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
P="$W/markprofile457-study";D=/tmp/zs-markprofile457-src;stem=/tmp/zs-markprofile457-final.test
echo "unit=457 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$stem" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then
 (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" ZEROS3_MARK457_RECEIPTS="$P" "$stem" -test.run '^TestBacklogMarkProfile457$' -test.v -test.memprofilerate=65536 -test.timeout=12m) >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
 if [ "$r" = 0 ];then
  for f in "$P"/*-before.pb.gz;do name="${f%-before.pb.gz}";go tool pprof -top -alloc_space -base "$f" "$stem" "$name-after.pb.gz" >"$name-diff.txt" 2>&1;done
 fi
fi
echo "unit=457 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
