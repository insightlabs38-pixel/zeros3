#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
commit=b51a46e774bd71e13486f32218390466a57d5fce
want=537af41e4a1f5121cfc9756e4c127202643f7f05
src=ma2502/tmp/exact-integration.go
if [ ! -s "$src" ];then
 tmp="$(mktemp ma2502/tmp/.download.XXXXXX)"
 trap 'rm -f -- "$tmp"' EXIT
 curl -fsSL --connect-timeout 12 --max-time 55 --retry 1 "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/$commit/zeros3.go" -o "$tmp"
 test "$(git hash-object "$tmp")" = "$want"
 mv "$tmp" "$src"
fi
test "$(git hash-object "$src")" = "$want"
t="$(mktemp -d /tmp/zeros3-integration-preflight.XXXXXX)";trap 'rm -rf -- "$t"' EXIT
{
 printf 'source %s %s\n' "$commit" "$want"
 for f in ma2486/df87-preview-proof-memory-and-warm-fill.patch ma2493/df87-preview-compressed-input-scratch.patch ma2488/df87-preview-identical-proof-sharing.patch ma2496/df84-85-sync-metadata-wire-bundle.patch ma2452/df87-preview-representation-job-intersection.patch;do
  cp "$src" "$t/zeros3.go"
  if log="$(patch --batch --fuzz=0 -d "$t" -p1 <"$f" 2>&1)" && ! grep -q 'FAILED' <<<"$log";then
   printf 'applied %s %s\n' "$f" "$(git hash-object "$t/zeros3.go")"
  else
   printf 'conflict %s\n' "$f"
  fi
 done
} >ma2502/raw/compat.txt
printf '0\n' >ma2502/run.exit
