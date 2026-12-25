#!/bin/bash
W="$1";deadline=$((SECONDS+7200))
while ! grep -q '^unit=455 terminal=' "$W/independent-queue-455.txt"; do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
P="$W/sqlitegroup456-study"
echo "unit=456 start=$(date -u +%FT%TZ)"
python "$P/group_pages.py" /tmp/zs-sqlite445-corpus >"$P/panel.txt" 2>&1;r=$?
if [ "$r" = 0 ];then python "$P/group_pages.py" /tmp/zs-sqlitepage451-holdout >"$P/holdout-panel.txt" 2>&1;r=$?;fi
echo "$r">"$P/panel.exit";echo "unit=456 terminal=$(date -u +%FT%TZ) panel=$r"
