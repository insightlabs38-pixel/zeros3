#!/bin/bash
# F31 scored queue (post-freeze copy, adds post-hoc arms MEM3 and COUP3): each line "NAME|BG|ARM|REGIME|SEED|MIXSET"; skips runs already summarized.
F31=/home/user/f31; cd $F31
W="get_range:40,get_small:25,head:10,list:5,put_small:14,put_med:5,ingest:0.1"
H="get_range:20,get_small:45,head:10,list:10,put_small:10,put_med:4,ingest:1"
while IFS='|' read -r NAME BG ARM REG SEED MS; do
  [ -z "$NAME" ] && continue
  grep -q "\"run\": \"$NAME\"" $F31/stage/raw/results.jsonl 2>/dev/null && continue
  unset QUOTA MEM GOMEMLIM BURST
  SRVENV=""; EXTRA=""; ZBIN=zeros3lab
  case $REG in R3-*) RATE=${REG#R3-};; Q15-150) RATE=150; QUOTA=1.5;; MT-300) RATE=300; MEM=400; GOMEMLIM=320;; esac
  case $ARM in GOV) SRVENV="ZEROS3_F31_GOV=1";; MEM2) SRVENV="ZEROS3_F31_MEM=2";; COUP) SRVENV="ZEROS3_F31_GOV=1 ZEROS3_F31_MEM=2";; MEM3) SRVENV="ZEROS3_F31_MEM=3";; PLIM) ZBIN=zeros3lab.plim;; COUP3) SRVENV="ZEROS3_F31_GOV=1 ZEROS3_F31_MEM=3";;
    KW1) EXTRA="-maintenance-workers 1";; KAD) EXTRA="-background-yield adaptive";; KDU) EXTRA="-maintenance-duty-percent 50";; esac
  MIX=$W; ING=48
  LGX=""; if [ "$MS" = H ]; then MIX=$H; BURST="10,0.3,2.5"; LGX="-ingest-mib 32"; fi
  export LGX
  export ZBIN NAME BG RATE QUOTA MEM GOMEMLIM BURST SRVENV EXTRA MIX SEED FIX=$F31/fix/base DUR=40 WARM=5 PREFIX=r/
  $F31/stage/code/run1.sh > /dev/null 2>&1
  python3 $F31/stage/code/anal.py $F31/runs/$NAME | python3 -c "
import sys,json; d=json.loads(sys.stdin.read()); d.update(bg='$BG',arm='$ARM',reg='$REG',seed=$SEED,mix='$MS',failcnt=open('$F31/runs/$NAME/cg_mem_failcnt').read().strip()); print(json.dumps(d))" >> $F31/stage/raw/results.jsonl
  # keep raw: per-request CSV and samples, compressed
  gzip -f $F31/runs/$NAME/req.csv $F31/runs/$NAME/srv.jsonl
done
