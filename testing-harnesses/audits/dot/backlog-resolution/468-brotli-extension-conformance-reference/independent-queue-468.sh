#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+7200))
while ! grep -q '^unit=467 terminal=' "$W/independent-queue-467.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
P="$W/sharedbr468-study";D=/tmp/zs-sharedbr468-src;stem=/tmp/zs-sharedbr468-final.test;C=/tmp/zs-sharedbr468-corpus
mkdir -p "$C";echo "unit=468 oracle_start=$(date -u +%FT%TZ)"
gcc -O2 "$P/oracle.c" -o /tmp/zs-sharedbr468-oracle -lbrotlienc -lbrotlidec -lbrotlicommon >"$P/oracle-build.txt" 2>&1;r=$?;echo "$r">"$P/oracle-build.exit"
if [ "$r" = 0 ];then
 python "$P/generate.py" "$W" "$C" /tmp/zs-sharedbr468-oracle >"$C/receipts.json" 2>"$P/oracle-generation.txt";r=$?;echo "$r">"$P/oracle-generation.exit";cp "$C/receipts.json" "$P/"
fi
if [ "$r" = 0 ];then
 (cd "$D";go test -c -o "$stem" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
 if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BR468_CORPUS="$C" "$stem" -test.run '^TestBacklogSharedBr468$' -test.v -test.timeout=12m) >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
fi
echo "unit=468 terminal=$(date -u +%FT%TZ) result=$r"
