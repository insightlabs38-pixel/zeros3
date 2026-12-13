#!/bin/bash
# F31 sync study (frozen in FROZEN_SYNC.md before any scored run): lines "NAME|BG|ARM|SEED"; all arms use
# bin/zeros3lab.sync (fsync counting); regime R3-300, ingest-heavier mix I; appends to raw/sync.jsonl.
F31=/home/user/f31; cd $F31
I="get_range:20,get_small:35,head:5,list:5,put_small:25,put_med:9,ingest:1"
while IFS='|' read -r NAME BG ARM SEED; do
  [ -z "$NAME" ] && continue
  grep -q "\"run\": \"$NAME\"" $F31/stage/raw/sync.jsonl 2>/dev/null && continue
  unset QUOTA MEM GOMEMLIM BURST; EXTRA=""; ZBIN=zeros3lab.sync
  case $ARM in INC) SRVENV="";; SW1) SRVENV="ZEROS3_CAS_SYNC_WORKERS=1";; SW16) SRVENV="ZEROS3_CAS_SYNC_WORKERS=16";; B32) SRVENV="ZEROS3_CAS_BATCH_MIB=32";; esac
  LGX="-ingest-mib 16"; RATE=300; MIX=$I
  export LGX ZBIN NAME BG RATE SRVENV EXTRA MIX SEED FIX=$F31/fix/base DUR=40 WARM=5 PREFIX=r/
  $F31/stage/code/run1.sh > /dev/null 2>&1
  python3 $F31/stage/code/anal.py $F31/runs/$NAME | python3 -c "
import sys,json; d=json.loads(sys.stdin.read()); d.update(bg='$BG',arm='$ARM',reg='R3-300',seed=$SEED,mix='I'); print(json.dumps(d))" >> $F31/stage/raw/sync.jsonl
  gzip -f $F31/runs/$NAME/req.csv $F31/runs/$NAME/srv.jsonl
done
