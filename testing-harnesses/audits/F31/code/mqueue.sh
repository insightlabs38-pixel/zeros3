#!/bin/bash
# F31 multi-store queue: lines "NAME|BG|N|SEED|ARM"; total offered rate 600 req/s split over N stores.
F31=/home/user/f31; cd $F31
W="get_range:40,get_small:25,head:10,list:5,put_small:14,put_med:5,ingest:0.1"
while IFS='|' read -r NAME BG N SEED ARM; do
  [ -z "$NAME" ] && continue
  grep -q "\"run\": \"$NAME\"" $F31/stage/raw/multi.jsonl 2>/dev/null && continue
  SRVENV=""; [ "$ARM" = GOV ] && SRVENV="ZEROS3_F31_GOV=1"
  export NAME BG N SEED SRVENV RATE=600 DUR=40 WARM=5 MIX=$W
  $F31/stage/code/runmulti.sh > /dev/null 2>&1
  python3 $F31/stage/code/multianal.py $F31/runs/$NAME | python3 -c "
import sys,json; d=json.loads(sys.stdin.read()); d.update(bg='$BG',arm='$ARM',seed=$SEED); print(json.dumps(d))" >> $F31/stage/raw/multi.jsonl
  gzip -f $F31/runs/$NAME/req*.csv $F31/runs/$NAME/srv*.jsonl
done
