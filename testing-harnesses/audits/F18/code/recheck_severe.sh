#!/bin/bash
# F18 recheck of the severe earlier findings at 48f26a3 with their own reproducers, unchanged:
# F8-002 HIGH (F8 code/e2_fscopy_backup.sh) and F14-001 CRITICAL (F14 code/x3_collect_lost_stub.sh one|all).
# usage: recheck_severe.sh ZBIN AUDITS_DIR SCRATCH OUT.log
set -u
ZBIN=$(readlink -f "$1"); A=$(readlink -f "$2"); S=$3; OUT=$4
export ZBIN
run() { # name cmd...
  local w="$S/$1"; rm -rf "$w"; mkdir -p "$w"
  echo "=== $1 ($(date -u +%FT%TZ)) ZBIN sha256 $(sha256sum "$ZBIN" | cut -c1-16)"
  shift; W="$w" F8="$A/F8/code" "$@" 2>&1
  pkill -f "serve -store $w/" 2>/dev/null; true
}
{
run f8-e2 bash "$A/F8/code/e2_fscopy_backup.sh"
run f14-x3-one bash "$A/F14/code/x3_collect_lost_stub.sh" one
run f14-x3-all bash "$A/F14/code/x3_collect_lost_stub.sh" all
} >"$OUT"
