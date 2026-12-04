#!/usr/bin/env bash
set -euo pipefail
bin=$1; out=$2
for i in {1..12}; do
 variants=(base compare)
 if ((i%2==0)); then variants=(compare base); fi
 for v in "${variants[@]}"; do
  rc=0
  "$bin/ma9-$v.test" -test.v -test.run '^TestOrdinaryOpenUsesNamespaceCheckpoint$' > "$out/open-$v-$i.log" 2>&1 || rc=$?
  printf '%s\t%s\t%s\n' "$i" "$v" "$rc"
  if [[ $rc != 0 ]]; then grep -q 'suffix open: gen true' "$out/open-$v-$i.log"; fi
 done
done
