#!/bin/bash
W="$1";deadline=$((SECONDS+7200))
while ! grep -q '^unit=466 terminal=' "$W/independent-queue-466.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
P="$W/textcontext467-study";echo "unit=467 start=$(date -u +%FT%TZ)"
python "$P/context_lanes.py" "$W" >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
echo "unit=467 terminal=$(date -u +%FT%TZ) panel=$r"
