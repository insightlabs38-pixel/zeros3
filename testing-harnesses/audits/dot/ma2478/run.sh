#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
old="$PWD/recovery-df87-16a1be9/zeros3.go"
test "$(git hash-object "$old")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
tmp="$(mktemp -d /tmp/zeros3-proof-rebase.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
cp "$old" "$tmp/zeros3.go"
patch -s --batch --fuzz=0 -d "$tmp" -p1 <ma2478/df87-cbc-source-only.patch
new="$(git hash-object "$tmp/zeros3.go")"
test "$new" = bd00a1b7e54c63f347d2d1427cdc979eb1b2876b
cp "$tmp/zeros3.go" ma2478/tmp/exact-preview.go
printf 'source %s\n' "$new" >ma2478/raw/compat.txt
for f in ma2452/df87-preview-representation-job-intersection.patch ma2470/df87-preview-verify-planner-bundle.patch ma2471/df87-preview-distinct-read-plan.patch ma2472/df87-preview-verifier-hash-scratch.patch;do
 cp ma2478/tmp/exact-preview.go "$tmp/zeros3.go"
 if log="$(patch --batch --fuzz=0 -d "$tmp" -p1 <"$f" 2>&1)" && ! grep -q 'FAILED' <<<"$log";then
  printf 'applied %s %s\n' "$f" "$(git hash-object "$tmp/zeros3.go")"
 else
  printf 'conflict %s\n' "$f"
 fi
done >>ma2478/raw/compat.txt
printf '0\n' >ma2478/run.exit
