#!/bin/bash
# All families, arms interleaved pin, cand, cand, pin (two runs each).
for sf in dev/las dev/ept dev/sbet dev/shp dev/ctl ho/las ho/fits ho/ctl; do
  set=${sf%/*}; fam=${sf#*/}
  for ar in pin:1 cand:1 cand:2 pin:2; do
    pkill -f 'zeros3-(pin|cand) serve'; sleep 0.5
    echo "$(date -u +%T) $set $fam $ar"
    /home/user/f54src/e2e.sh $set $fam ${ar%:*} ${ar#*:}
  done
done
echo done
