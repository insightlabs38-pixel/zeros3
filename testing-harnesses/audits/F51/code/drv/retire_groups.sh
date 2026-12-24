#!/bin/bash
# F51 retirement cost by physical layout. usage: retire_groups.sh SETTLED_STORE OUT ARM BIN RETIRE_BUCKET
# ARM cur: the settled store as it is; ARM owner: first one full rewrite with `repack -owner-groups` (patch 0004:
# records grouped by the owner that alone reaches them, shared ones apart), and -owner-groups on every repack after.
# Then retire RETIRE_BUCKET (delete keys and bucket, prune history), gc, default repack, full repack.
set -euo pipefail
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_REGION
SRC=$1 OUT=$2 ARM=$3 BIN=$4 RB=$5; PORT=${PORT:-9163}; ST=$OUT/store
rm -rf $OUT; mkdir -p $OUT; cp -a $SRC $ST
j() { echo "$1" >> $OUT/layout.jsonl; }
ms() { echo $(( ($(date +%s%N)-$1)/1000000 )); }
act() { "$BIN" stats -store $ST -json | python3 -I -c 'import json,sys; print(json.load(sys.stdin)["actual_store_file_bytes"])'; }
rp() { python3 -I -c "import json; d=json.load(open('$1')); print(json.dumps({k:d.get(k) for k in ['packs_rewritten','bytes_read','bytes_written','bytes_deleted','bytes_reclaimed']}))"; }
OG=""; [ $ARM = owner ] && OG=-owner-groups
j "{\"arm\":\"$ARM\",\"phase\":\"start\",\"actual\":$(act)}"
if [ $ARM = owner ]; then s=$(date +%s%N); "$BIN" repack -store $ST -apply -max-live-percent 100 -recompress $OG -json > $OUT/relayout.json; "$BIN" gc -store $ST -apply > /dev/null
  j "{\"arm\":\"$ARM\",\"phase\":\"relayout\",\"ms\":$(ms $s),\"actual\":$(act),\"repack\":$(rp $OUT/relayout.json)}"; fi
"$BIN" serve -store $ST -addr 127.0.0.1:$PORT > $OUT/serve.log 2>&1 & SP=$!
for i in $(seq 1 100); do curl -s -o /dev/null http://127.0.0.1:$PORT/ && break; sleep 0.1; done
/home/user/bin/f51lab delall -endpoint http://127.0.0.1:$PORT -bucket $RB > /dev/null; kill $SP; wait $SP 2>/dev/null || true
"$BIN" versions prune -store $ST -bucket $RB -keep-last 0 -apply > /dev/null
j "{\"arm\":\"$ARM\",\"phase\":\"logical-retire\",\"actual\":$(act)}"
s=$(date +%s%N); "$BIN" gc -store $ST -apply -json > $OUT/gc.json; j "{\"arm\":\"$ARM\",\"phase\":\"gc\",\"ms\":$(ms $s),\"actual\":$(act),\"gc_bytes_deleted\":$(python3 -I -c "import json; print(json.load(open('$OUT/gc.json'))['bytes_deleted'])")}"
s=$(date +%s%N); "$BIN" repack -store $ST -apply $OG -json > $OUT/repack.json; j "{\"arm\":\"$ARM\",\"phase\":\"repack-default\",\"ms\":$(ms $s),\"actual\":$(act),\"repack\":$(rp $OUT/repack.json)}"
s=$(date +%s%N); "$BIN" repack -store $ST -apply -max-live-percent 100 $OG -json > $OUT/repack100.json; "$BIN" gc -store $ST -apply > /dev/null
j "{\"arm\":\"$ARM\",\"phase\":\"repack-all\",\"ms\":$(ms $s),\"actual\":$(act),\"repack\":$(rp $OUT/repack100.json)}"
"$BIN" verify -store $ST -deep > $OUT/verify.txt 2>&1 && echo verify-ok >> $OUT/verify.txt
"$BIN" stats -store $ST -by-owner -json > $OUT/after.owners.json
cat $OUT/layout.jsonl
