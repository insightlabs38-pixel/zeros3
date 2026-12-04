#!/bin/bash
# F18 recheck of F8-001 CRITICAL (remote collect fails open) at 48f26a3 with F8's own reproducer, unchanged:
# code/e1_collect_failopen.sh eacces|nosidecar|magic. usage: recheck_f8001.sh ZBIN AUDITS_DIR SCRATCH OUT.log
# SCRATCH and every parent must be traversable by uid 65534: the eacces variant runs collect as that user (run 1
# used a scratch under a 0700 directory, so collect stopped at mkdir before reaching the stub).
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
for v in eacces nosidecar magic; do run "f8-e1-$v" bash "$A/F8/code/e1_collect_failopen.sh" $v; done
} >"$OUT"
