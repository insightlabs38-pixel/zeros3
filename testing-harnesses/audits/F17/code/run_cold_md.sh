#!/bin/bash
# Track A in the real engine: one plain store of FAMILY, then the production cold path (tier policy cold + tier
# rebalance -apply) by the base binary (89cf2f4, its own one-dictionary rule) and by the research writer with each
# solver plan (ZEROS3_F17_COLDPLAN); every lane is verified -deep by the BASE binary.
# usage: [F17_EVERY_K=k] run_cold_md.sh FAMILY[=a+b] CORPUS MANIFEST CTXDIR TAG...
set -e
spec=$1 corpus=$2 man=$3 ctx=$4; shift 4; fam=${spec%%=*}   # spec may be name=a+b; F17_EVERY_K as Track A
B=/home/user/f17/bin/zeros3-89cf2f4; M=/home/user/f17/bin/zeros3-md; W=/home/user/f17/cold; OUT=/home/user/f17/raw/cold-md.jsonl
cd /home/user/f17/bin
F17L_CORPUS=$corpus F17L_MANIFEST=$man F17L_WORK=$W F17L_SCENARIO=put F17L_FAMILY=$spec F17L_OUT=$OUT ./f17life3.test -test.run TestF17Life -test.count=1 -test.timeout 0 2>&1 | tail -1
lane() { # name binary [plan]
  name=$1 Z=$2 plan=$3 dst=$W/$fam-$1
  rm -rf -- "$dst"; cp -a $W/$fam "$dst"; rm -f "$dst/LOCK"; rm -rf -- "$dst/plan-cache"
  $Z tier init -store "$dst" -tier cold >/dev/null
  for sc in current history; do $Z tier policy set -store "$dst" -scope $sc -tier cold >/dev/null; done
  t0=$(date +%s.%N)
  if [ -n "$plan" ]; then log=$(ZEROS3_F17_COLDPLAN=$plan ZEROS3_F17_COLDDICTS=$ctx/$fam/dicts $Z tier rebalance -store "$dst" -apply 2>&1 >/dev/null | grep F17COLDPLAN | tr '\n' ';'); else $Z tier rebalance -store "$dst" -apply >/dev/null; log=""; fi
  t1=$(date +%s.%N); rm -f "$dst/LOCK"
  $B verify -store "$dst" -deep >/dev/null 2>&1 && v=ok || v=FAIL; rm -f "$dst/LOCK"
  packs=$(find "$dst/tiers/cold/packs" -type f -name '*.pack' -printf '%b\n' | awk '{s+=$1*512} END{print s+0}')
  psize=$(find "$dst/tiers/cold/packs" -type f -name '*.pack' -printf '%s\n' | awk '{s+=$1} END{print s+0}')
  npk=$(find "$dst/tiers/cold/packs" -type f -name '*.pack' | wc -l)
  alloc=$(find "$dst" -type f -printf '%b\n' | awk '{s+=$1*512} END{print s+0}')
  echo "{\"family\":\"$fam\",\"lane\":\"$name\",\"writer\":\"$(basename $Z)\",\"cold_pack_alloc\":$packs,\"cold_pack_bytes\":$psize,\"cold_packs\":$npk,\"store_alloc\":$alloc,\"verify_deep_base_binary\":\"$v\",\"rebalance_s\":$(echo "$t1 - $t0" | bc),\"plan_log\":\"$log\"}" | tee -a $OUT
  rm -rf -- "$dst"
}
lane base $B
for tag in "$@"; do lane plan-$tag $M $ctx/$fam/plan-$tag.tsv; done
