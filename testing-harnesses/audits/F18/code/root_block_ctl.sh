#!/bin/bash
# F18 root split, part 2 (control only): does the root's cost come from coding each ~64 KiB CDC chunk on its own?
# Each root file (the inputs run_rootsplit.sh linked) is cut into fixed blocks of 64 KiB (the CDC target) and
# 256 KiB (the CDC maximum); every block is coded independently by zstd -19 and gzip -9 -n, sizes summed.
# usage: root_block_ctl.sh SCRATCH  (after run_rootsplit.sh SCRATCH)
cd "$(dirname "$0")/.."
set -u
C=$1/rootc; B=$1/rootblocks
for d in "$C"/root/*/; do
  fam=$(basename "$d"); [ "$fam" = tiny ] && continue
  f=$(ls "$d"* | head -1)
  w=$(zstd -q -19 -c < "$f" | wc -c)
  row="{\"kind\":\"F18_ROOTBLOCK\",\"family\":\"$fam\",\"logical\":$(stat -L -c %s "$f"),\"zstd19_whole_nolong\":$w"
  for bs in 65536 262144; do
    rm -rf "$B"; mkdir -p "$B"; split -b $bs -a 5 "$f" "$B/b."
    z=$(zstd -q -19 -c "$B"/b.* | wc -c); g=$(gzip -9 -n -c "$B"/b.* | wc -c)
    row="$row,\"blocks_$bs\":$(ls "$B" | wc -l),\"zstd19_per_$bs\":$z,\"gzip9_per_$bs\":$g"
  done
  echo "$row}" >> raw/rootsplit.jsonl
done
rm -rf "$B"
echo "ROOTBLOCK-DONE $(date -u +%T)"
