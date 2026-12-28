#!/usr/bin/env bash
set -euo pipefail
# Only ephemeral Go compiler artifacts, never source, receipts, or fixtures.
cd /tmp/zs-resume
until test "$(date -u +%s)" -ge "$(date -u -d '2026-12-28 19:04:35' +%s)";do sleep 5;done
end=$(( $(date -u +%s) + 1800 ))
receipt=/workspace/scratch/59970b1bf780/zs-dot-aged-compiler-cache.tsv
while test "$(date -u +%s)" -lt "$end";do
 free=$(df -Pk /tmp | awk 'NR==2 {print $4}')
 if test "$free" -lt 256000;then
  (
   flock -n 8 || exit 0
   find cache -type f -name '*-d' -size +30M -mmin +10 -printf '%T@ %s %p\n' | sort -n | sed -n '1,4p' | while read -r ts size path;do
    test "$(df -Pk /tmp | awk 'NR==2{print $4}')" -lt 256000 || break
    if test -f "$path" && test "$(stat -c %Y "$path")" -lt "$(( $(date +%s)-600 ))";then
     # Compiler cache entries are reproducible and content-addressed.
     printf '%s\t%s\t%s\n' "$(date -u +%FT%TZ)" "$size" "$path" >> "$receipt"
     rm -- "$path"
    fi
   done
  ) 8>/tmp/zs-cache-reclaim.lock
 fi
 sleep 10
done
