#!/usr/bin/env bash
set -euo pipefail
d=$1; p="$d/post-df124/list-steady"
export GOMAXPROCS=2
test "$(cat "$p/part-paced.exit")" = 0
# Reverse the original flank orientation. The identical persisted baseline
# is copied into two kinds of filesystem; Do not combine their statistics.
for fs in ext4 tmpfs; do
 if [[ "$fs" == ext4 ]]; then parent="$d/post-df124/fixture-tmp"; else parent=/tmp; fi
 for round in 1 2 3; do
  for arm in bitmap stock bitmap; do
   for case in dense:2 sparse:10; do
    name=${case%:*}; rate=${case#*:}
    f=$(mktemp -d "$parent/part-order-ablate.XXXXXX")
    cp -a --reflink=auto "$p/parts-durable-fixture/." "$f/"
    printf 'fs=%s round=%s arm=%s shape=%s rate=%s\n' "$fs" "$round" "$arm" "$name" "$rate"
    rc=0
    TIMEFORMAT='shell elapsed=%R user=%U system=%S cpu=%P'
    { time AUDIT_PART_FIXTURE="$f" AUDIT_PART_KEY="$name" AUDIT_PART_RATE_MS="$rate" "/tmp/zs-part-durable-$arm/part-pace.test" -test.run '^TestAuditPartBitmapPacedWriter$' -test.v; } || rc=$?
    rm -rf -- "$f"
    if [[ "$rc" != 0 ]]; then exit "$rc"; fi
   done
  done
 done
done
