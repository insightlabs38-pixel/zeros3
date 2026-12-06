#!/usr/bin/env bash
# Usage: run140.sh VISIBLE_BIN_DIR SQLITE_SOURCE GO_BINARY
set -euo pipefail
bin=$1 sqlite=$2 go=$3
export GOMAXPROCS=2 ZEROS3_DIRECT_PACK_MIB=0 ZEROS3_SMALL_OBJECT_STORAGE=off ZEROS3_MAINT_WORKERS=2
for corpus in sqlite go; do
 if [[ $corpus == sqlite ]]; then
   asset=$sqlite; k=4; conditions='adaptive:steady:0 adaptive:mixed:0 adaptive:idle:0 none:steady:0 adaptive:mixed:55'
 else
   asset=$go; k=3; conditions='adaptive:mixed:0 adaptive:idle:0'
 fi
 for i in $(seq 1 "$k"); do
  if ((i%2==0)); then order='byte count base'; else order='base count byte'; fi
  for cell in $conditions; do
   IFS=: read -r policy load duty <<< "$cell"
   for variant in $order; do
    printf 'PAIR140 %s %s %s %s %s %s\n' "$corpus" "$i" "$variant" "$policy" "$load" "$duty"
    ZS_MA140_VARIANT="$variant" ZS_MA140_ASSET="$asset" ZS_MA140_POLICY="$policy" ZS_MA140_DUTY="$duty" ZS_MA140_LOAD="$load" "$bin/$variant-online.test" -test.run '^TestMA140Online$' -test.timeout=40s
   done
  done
 done
done
