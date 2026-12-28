#!/bin/bash
# This is resource maintenance for the reproducible Go compiler cache only.
# Never touch original inputs, patches, evidence or currently young cache
# entries. Log to the workspace filesystem even if /tmp is full.
set -euo pipefail
cd /tmp/zs-resume
receipt=/workspace/scratch/59970b1bf780/zs-dot-aged-compiler-cache.tsv
threshold=$((250*1024*1024))
for ((step=0; step<90;step++));do
 avail=$(df -B1 --output=avail /tmp | tail -1 | tr -d ' ')
 if (( avail < threshold ));then
  list=$(mktemp /workspace/scratch/59970b1bf780/zs-compiler-reclaim.XXXXXX)
  find cache -type f -name '*-d' -size +30M -mmin +10 -printf '%s\t%p\n' > "$list"
  while IFS=$'\t' read -r n p;do
   if [[ "$p" == cache/*/*-d && -f "$p" ]];then
    rm -- "$p"
    printf '%s\t%s\t%s\n' "$(date -u +%FT%TZ)" "$n" "$p" >> "$receipt"
   fi
  done < "$list"
  rm -f -- "$list"
 fi
 sleep 20
done
