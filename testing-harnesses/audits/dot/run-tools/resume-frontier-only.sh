#!/usr/bin/env bash
# Resume an explicit audited native frontier. Never enumerate the historical roster.
set -euo pipefail
cd "$(dirname "$0")/.."
dry=false
if [[ "${1-}" == --dry-run ]];then dry=true;shift;fi
if (($#==0));then printf 'Usage: %s [--dry-run] maNUMBER ...\n' "$0" >&2;exit 2;fi
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
declare -A seen=()
for name in "$@";do
 [[ "$name" =~ ^ma[0-9]{4}$ ]] || { printf 'Unexpected stage: %s\n' "$name" >&2;exit 2; }
 [[ -z "${seen[$name]-}" ]] || { printf 'Duplicate: %s\n' "$name" >&2;exit 2; }
 seen[$name]=1
 [[ ! -L "$name" && -f "$name/run.sh" && ! -L "$name/run.sh" ]] ||
   { printf 'Restore exact scripts before running %s.\n' "$name" >&2;exit 2; }
done
if ! "$dry";then
 exec 8>resume-df103-current.lock
 flock -n 8 || { echo 'Another native frontier owns the wrapper; not starting a duplicate.' >&2;exit 75; }
fi
state=0
shopt -s nullglob
for name in "$@";do
 if [[ -e "$name/run.exit" ]];then
  ok=true
  if [[ -L "$name/run.exit" ]] || [[ "$(cat "$name/run.exit")" != 0 ]];then ok=false;fi
  needed=(focus race)
  if grep -q 'audit_df108_stamp ' "$name/run.sh";then needed+=(stamp);fi
  if grep -q 'run_executable_phase "linux-' "$name/run.sh";then needed+=(linux-amd64 linux-arm64);fi
  for phase in "${needed[@]}";do
   if [[ ! -f "$name/raw/$phase.log.$phase.sha256" ]];then ok=false;fi
  done
  count=0
  for mark in "$name"/raw/*.log.*.sha256;do
   [[ "$mark" == *-artifact.sha256 ]] && continue
   log="${mark%%.log.*}.log"
   if [[ ! -f "$log" || -L "$log" || -L "$mark" ]] ||
      [[ "$(sha256sum "$log" | awk '{print $1}')" != "$(awk '{print $2;exit}' "$mark")" ]];then
    ok=false
   fi
   count=$((count+1))
  done
  if "$ok" && ((count>0));then
   printf 'KEEP %s (%d matching phase receipts)\n' "$name" "$count"
  else
   printf 'RESTORE %s (existing marker but receipts differ; not rerunning)\n' "$name" >&2
   state=1
  fi
 elif "$dry";then
  printf 'PENDING %s (resume its own phase receipts)\n' "$name"
 else
  printf 'RESUME %s\n' "$name"
  if ! bash "$name/run.sh";then
   printf 'HELD %s (inspect phase log; later items may be independent)\n' "$name" >&2
   state=1
  fi
 fi
done
exit "$state"
