#!/bin/bash
# DF37 real-binary smoke: serve -maintenance all -maintenance-placement, signed PUTs, rotation + continuation,
# then the DF36 binary verifies the store deeply and plans no rebalance work.
set -u
SP=/tmp/claude-0/-home-user-zeros3/3faddb09-dc4a-54de-8f78-550516c62ab8/scratchpad
D=$SP/smoke-store; rm -rf $D; mkdir -p $D
AK=AKIADF37SMOKE0000001; SK=DF37SmokeSecretKey0123456789abcdefghijkl
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
$SP/z37 serve -store $D -addr 127.0.0.1:18937 -access-key $AK -secret-key $SK -region us-east-1 \
  -maintenance all -maintenance-placement -maintenance-interval 30s > $SP/smoke-serve.log 2>&1 &
PID=$!; sleep 1
C="curl -s -f --aws-sigv4 aws:amz:us-east-1:s3 --user $AK:$SK"
$C -X PUT http://127.0.0.1:18937/b > /dev/null || { echo "create bucket failed"; kill $PID; exit 1; }
for v in 0 1 2; do for k in 0 1 2 3 4 5 6 7 8 9; do
  head -c 600000 /dev/urandom > $SP/smoke-body; cp $SP/smoke-body $SP/smoke-k$k
  $C -X PUT --data-binary @$SP/smoke-body http://127.0.0.1:18937/b/k$k > /dev/null || echo "put failed"
done; done
$C -X POST http://127.0.0.1:18937/_zeros3/v1/maintenance > /dev/null
for i in $(seq 1 40); do sleep 1; S=$($C http://127.0.0.1:18937/_zeros3/v1/maintenance); \
  echo "$S" | python3 -c "import json,sys; d=json.load(sys.stdin); l=d.get('last') or {}; p=l.get('placement') or {}; print(d.get('passes'), d.get('continued'), d.get('continue_at'), p.get('rotated_bytes'), p.get('rotate_waiting'), p.get('misplaced_packs'), p.get('packs'))"; done | uniq | tee $SP/smoke-status.txt
for k in 0 1 2 3 4 5 6 7 8 9; do $C http://127.0.0.1:18937/b/k$k | cmp - $SP/smoke-k$k || echo "MISMATCH k$k"; done
kill -TERM $PID; wait $PID
echo "== DF36 binary verify -deep"; $SP/z36 verify -deep -store $D 2>&1 | tail -3
echo "== DF36 binary tier rebalance (dry run)"; $SP/z36 tier rebalance -store $D -json 2>&1 | python3 -c "import json,sys; d=json.load(sys.stdin); print({k:d.get(k) for k in ('packs_total','packs_compliant','packs_rewrite','packs_whole_move','misplaced_chunks')})"
echo "== DF37 binary verify -deep"; $SP/z37 verify -deep -store $D 2>&1 | tail -2
