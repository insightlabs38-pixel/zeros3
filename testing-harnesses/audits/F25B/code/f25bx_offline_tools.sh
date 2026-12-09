#!/bin/bash
# DF58's offline journal tools on a ZMF3 store and on its ZMF2 control (stores from TestF25BXKeepStores).
# usage: f25bx_offline_tools.sh KEEPDIR DF58_BINARY NEW_BINARY
K=$1 OLD=$2 NEW=$3
for s in zmf3 mixed control; do
  end=$($OLD journal inspect -store $K/$s -json | python3 -I -c 'import json,sys;j=json.load(sys.stdin);print(j["valid_end"],j["watermark"]["frame_offset"])')
  set -- $end
  for op in "unseal" "salvage -cut $1 -i-understand-data-loss" "salvage -cut $2 -i-understand-data-loss"; do
    w=$(mktemp -d); cp -a $K/$s/. $w/
    echo "== $s: journal $op"
    $OLD journal $op -store $w 2>&1 | tail -1 | sed "s#$w#STORE#g"; echo "exit=${PIPESTATUS[0]}"
    diff -rq $K/$s $w | sed "s#$K/$s#ORIG#g; s#$w#STORE#g"
    echo "FORMAT.json features: $(python3 -I -c 'import json,sys;print(json.load(open(sys.argv[1])).get("features"))' $w/FORMAT.json)"
    echo "DF58 stats afterwards: $($OLD stats -store $w 2>&1 | tail -1 | sed "s#$w#STORE#g")"
    echo "new build verify -deep afterwards: $($NEW verify -store $w -deep 2>&1 | tail -1)"
    rm -rf $w
  done
done
