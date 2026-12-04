#!/bin/bash
# F18 backup control: restic 0.17.3 (DF28's pinned release, sha256 5097faed...; CDC + zstd auto, encrypted) backs
# up the F18 corpus split once, every version a distinct file (the same retained history the engine store holds).
# usage: restic_lane.sh RESTIC CORPUS SPLIT WORK OUT.jsonl
set -euo pipefail
R=$1 corpus=$2 split=$3 w=$4 out=$5
rm -rf "$w"; mkdir -p "$w/restore"
export RESTIC_PASSWORD=f18 RESTIC_REPOSITORY="$w/repo" RESTIC_CACHE_DIR="$w/cache"
$R init -q
tree="$corpus/$split"
logical=$(find "$tree" -type f -printf '%s\n' | awk '{s+=$1} END{print s}')
TIMEFORMAT='%R %U %S'
{ time $R backup -q "$tree" >/dev/null; } 2> "$w/time.b"
alloc=$(find "$w/repo" -type f -printf '%b\n' | awk '{s+=$1*512} END{print s}')
{ time $R restore -q latest --target "$w/restore" >/dev/null; } 2> "$w/time.r"
diff -r "$tree" "$w/restore$tree" >/dev/null && exact=true || exact=false
read br bu bs < "$w/time.b"; read rr ru rs < "$w/time.r"
printf '{"kind":"F18_RESTIC","system":"restic-0.17.3","split":"%s","logical":%s,"alloc":%s,"backup_s":%s,"backup_cpu_s":%s,"restore_s":%s,"restore_cpu_s":%s,"exact":%s}\n' \
  "$split" "$logical" "$alloc" "$br" "$(echo "$bu + $bs" | bc)" "$rr" "$(echo "$ru + $rs" | bc)" "$exact" | tee -a "$out"
rm -rf "$w"
