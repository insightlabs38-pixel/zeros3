#!/bin/bash
# F51 retirement and isolation economics. usage: retire.sh BIN OUT RETIRE_BUCKET SNAP_AT tenant=dir...
# shared arm: all tenants in one store; isolated arm: one store per tenant. Both settled the same way
# (repack -recompress, gc). Then RETIRE_BUCKET is retired in the shared store (delete keys and bucket,
# prune its history, gc, repack) and the isolated store of that tenant is deleted.
set -euo pipefail
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_REGION
BIN=$1 OUT=$2 RB=$3 SNAP_AT=$4; shift 4
LAB=${LAB:-/home/user/bin/f51lab}; PORT=${PORT:-9154}; D=$(dirname $0)
rm -rf $OUT; mkdir -p $OUT
j() { echo "$1" >> $OUT/retire.jsonl; }
ms() { echo $(( ($(date +%s%N)-$1)/1000000 )); }
bytes() { du -sb --apparent-size $1 | cut -f1; }
alloc() { du -sB1 $1 | cut -f1; }
settle() { local s=$(date +%s%N); "$BIN" repack -store $1 -apply -recompress -json > $1.settle.json; "$BIN" gc -store $1 -apply -json > /dev/null
  j "{\"arm\":\"$2\",\"phase\":\"settle\",\"ms\":$(ms $s),\"apparent\":$(bytes $1),\"allocated\":$(alloc $1)}"; }
# shared
"$D/build_store.sh" "$BIN" $OUT/shared $PORT $OUT/shared.oracle $SNAP_AT "$@" > $OUT/shared.build.txt
j "{\"arm\":\"shared\",\"phase\":\"built\",\"apparent\":$(bytes $OUT/shared),\"allocated\":$(alloc $OUT/shared)}"
settle $OUT/shared shared
"$BIN" stats -store $OUT/shared -by-owner -json > $OUT/shared.owners.json
"$BIN" stats -store $OUT/shared -json > $OUT/shared.stats.json
# isolated
for t in "$@"; do b=${t%%=*}
  "$D/build_store.sh" "$BIN" $OUT/iso-$b $PORT $OUT/iso-$b.oracle $SNAP_AT "$t" > $OUT/iso-$b.build.txt
  settle $OUT/iso-$b iso-$b
  "$BIN" stats -store $OUT/iso-$b -json > $OUT/iso-$b.stats.json
done
# retire RB in the shared store
"$BIN" serve -store $OUT/shared -addr 127.0.0.1:$PORT > $OUT/shared.serve2.log 2>&1 & SP=$!
for i in $(seq 1 100); do curl -s -o /dev/null http://127.0.0.1:$PORT/ && break; sleep 0.1; done
s=$(date +%s%N); "$LAB" delall -endpoint http://127.0.0.1:$PORT -bucket $RB > /dev/null
"$BIN" snapshot list -endpoint http://127.0.0.1:$PORT -json > $OUT/snapshots.json
for id in $(python3 -I -c "import json,sys
d=json.load(open('$OUT/snapshots.json'))
for x in (d if isinstance(d,list) else d.get('snapshots',[])):
  if x.get('source_bucket')=='$RB': print(x.get('snapshot_id') or x.get('id'))"); do "$BIN" snapshot delete -endpoint http://127.0.0.1:$PORT $id > /dev/null; done
kill $SP; wait $SP 2>/dev/null || true
"$BIN" versions prune -store $OUT/shared -bucket $RB -keep-last 0 -apply -json > $OUT/retire.prune.json
j "{\"arm\":\"shared\",\"phase\":\"logical-retire\",\"ms\":$(ms $s),\"apparent\":$(bytes $OUT/shared),\"allocated\":$(alloc $OUT/shared)}"
s=$(date +%s%N); "$BIN" gc -store $OUT/shared -apply -json > $OUT/retire.gc.json
j "{\"arm\":\"shared\",\"phase\":\"gc\",\"ms\":$(ms $s),\"apparent\":$(bytes $OUT/shared),\"allocated\":$(alloc $OUT/shared)}"
s=$(date +%s%N); "$BIN" repack -store $OUT/shared -apply -json > $OUT/retire.repack.json
j "{\"arm\":\"shared\",\"phase\":\"repack-default\",\"ms\":$(ms $s),\"apparent\":$(bytes $OUT/shared),\"allocated\":$(alloc $OUT/shared)}"
s=$(date +%s%N); "$BIN" repack -store $OUT/shared -apply -max-live-percent 100 -json > $OUT/retire.repack100.json; "$BIN" gc -store $OUT/shared -apply > /dev/null
j "{\"arm\":\"shared\",\"phase\":\"repack-all\",\"ms\":$(ms $s),\"apparent\":$(bytes $OUT/shared),\"allocated\":$(alloc $OUT/shared)}"
"$BIN" stats -store $OUT/shared -by-owner -json > $OUT/shared.after.owners.json
"$BIN" verify -store $OUT/shared -deep > $OUT/shared.verify.txt 2>&1 && echo verify-ok >> $OUT/shared.verify.txt
# isolated: retiring the tenant deletes its store
s=$(date +%s%N); freed=$(bytes $OUT/iso-$RB); rm -rf $OUT/iso-$RB
j "{\"arm\":\"iso-$RB\",\"phase\":\"retire-delete-store\",\"ms\":$(ms $s),\"freed_apparent\":$freed}"
cat $OUT/retire.jsonl
