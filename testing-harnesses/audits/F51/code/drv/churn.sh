#!/bin/bash
# F51 pricing/churn timeline on one store (authentic histories). usage: churn.sh BIN OUTDIR A_DIR B_DIR C_DIR
# Owners: A (team-a), B (team-b, overlaps A's project), C (team-c, unrelated), D (team-d, mirrors A's current tree).
# Each step changes only the owners named in it; after each, `stats -by-owner -json` is recorded.
set -euo pipefail
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_REGION
BIN=$1 OUT=$2 A=$3 B=$4 C=$5
LAB=${LAB:-/home/user/bin/f51lab}; PORT=${PORT:-9152}; ST=$OUT/store
rm -rf $OUT; mkdir -p $OUT; : > $OUT/oracle.jsonl
EP=http://127.0.0.1:$PORT
up() { "$BIN" serve -store $ST -addr 127.0.0.1:$PORT >> $OUT/serve.log 2>&1 & SP=$!; for i in $(seq 1 100); do curl -s -o /dev/null $EP/ && break; sleep 0.1; done; }
down() { kill $SP; wait $SP 2>/dev/null || true; }
rec() { local s=$(date +%s%N); "$BIN" stats -store $ST -by-owner -json > $OUT/step-$1.json; echo "{\"step\":\"$1\",\"by_owner_ms\":$(( ($(date +%s%N)-s)/1000000 ))}" >> $OUT/timing.jsonl
  for b in team-a team-b team-c team-d; do s=$(date +%s%N); "$BIN" stats -store $ST -bucket $b -json > $OUT/step-$1-scoped-$b.json 2>/dev/null || true
    echo "{\"step\":\"$1\",\"scoped\":\"$b\",\"ms\":$(( ($(date +%s%N)-s)/1000000 ))}" >> $OUT/timing.jsonl; done; }
putv() { "$LAB" put -endpoint $EP -bucket $1 -dir $2 -conc 8 -oracle $OUT/oracle.jsonl > /dev/null; }
nver() { ls -d $1/[0-9][0-9] | wc -l; }
up
for v in $(seq 0 $(( $(nver $A) - 1 ))); do vv=$(printf %02d $v); putv team-a $A/$vv; putv team-c $C/$vv 2>/dev/null || true
  [ $v = 4 ] && "$BIN" snapshot create -endpoint $EP s3://team-a > /dev/null; done
down; rec 1-a-and-c
up; for v in $(seq 0 $(( $(nver $B) - 1 ))); do putv team-b $B/$(printf %02d $v); done; down; rec 2-b-ingests
"$BIN" versions prune -store $ST -bucket team-b -keep-last 1 -apply > $OUT/prune-b.txt; rec 3-b-prunes-history
up; "$LAB" delall -endpoint $EP -bucket team-b > /dev/null; down
"$BIN" versions prune -store $ST -bucket team-b -keep-last 0 -apply > /dev/null; rec 4-b-retires
up; last=$(printf %02d $(( $(nver $A) - 1 ))); putv team-d $A/$last; down; rec 5-d-mirrors-a
up; "$LAB" verify -endpoint $EP -oracle $OUT/oracle.jsonl -skip-buckets team-b > $OUT/verify-final.txt 2>&1 || true; down
cat $OUT/verify-final.txt
