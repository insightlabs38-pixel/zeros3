#!/bin/bash
W="$1"; P="$W/planzip482-budget"
deadline=$((SECONDS+7200))
while ! grep -q '^unit=481 terminal=' "$W/independent-queue-481.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
echo "unit=482 start=$(date -u +%FT%TZ)"
(cd /tmp/zs-planzip478-src; GOMAXPROCS=2 GOGC=90 ZEROS3_PLAN_CACHE=1 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-planzip478.test -test.run '^TestBacklogPlanZip478$' -test.v -test.timeout=20m) >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
echo "unit=482 terminal=$(date -u +%FT%TZ) panel=$r"
