#!/bin/bash
# compat.sh PIN NEW STORE WORK : the pin's build on a store that this one protects, and back
P=$1; N=$2; W=$4; rm -rf $W; cp -a --sparse=always $3 $W; q(){ echo "== $1"; shift; "$@" 2>&1 | tail -2 | cut -c1-260; echo "exit ${PIPESTATUS[0]}"; }
q "pin verifies" $P verify -deep -store $W
q "pin: protect sync" $P protect sync -store $W
$P serve -store $W -addr 127.0.0.1:18233 -maintenance gc -maintenance-interval 1s >$W.log 2>&1 & S=$!; sleep 2; echo from the pin >$W.x
q "pin serves and writes" $P sync -endpoint http://127.0.0.1:18233 $W.x s3://b/pin; sleep 2; kill $S; wait $S 2>/dev/null; grep -o 'online repair runs[^"]*' $W.log | head -1; grep -o '"protect":{[^}]*}[^}]*}' $W.log | tail -1 | cut -c1-300
q "this build checks" $N protect check -store $W; $N protect check -store $W | grep -A3 -E "damaged|unavail|unrep"
dd if=/dev/urandom of=$W/FORMAT.json bs=100 count=1 conv=notrunc status=none
q "FORMAT.json damaged after the pin wrote" $N verify -store $W
q "sync" $N protect sync -store $W; q "check" $N protect check -store $W
q "version 1 store of the pin: protect sync" $N protect sync -store ${5:-/nonexistent}
