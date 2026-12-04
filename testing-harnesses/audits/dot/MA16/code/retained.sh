#!/usr/bin/env bash
set -euo pipefail
go=$(realpath "$1"); scratch=$(realpath "$2")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
for side in base windowlogical; do
 w="$scratch/variants/$side"
 cp "$here"/ma16{,_retained}_test.go "$w/"
 (cd "$w"; "$go" test -c -o "$scratch/ret-$side.test" zeros3.go ma16_test.go ma16_retained_test.go)
done
out="$scratch/raw/retained.log"; : > "$out"
for i in {1..5}; do
 order=(base windowlogical); if (( i % 2 == 0 )); then order=(windowlogical base); fi
 for side in "${order[@]}";do
   {
    printf 'TRIAL %d %s\n' "$i" "$side"
    "$scratch/ret-$side.test" -test.v -test.run '^TestMA16RetainedWindow$'
   } >> "$out" 2>&1
 done
done
python3 - "$out" <<'PY'
import re,statistics,sys
results={'base':[],'windowlogical':[]}
for l in open(sys.argv[1]):
 if l.startswith('TRIAL'): side=l.split()[2]
 elif match:=re.search(r'delta=(-?\d+)',l): results[side].append(int(match[1]))
assert all(len(v)==5 for v in results.values())
for k,v in results.items(): print(k,int(statistics.median(v)),min(v),max(v),sep='\t')
print('pairedDelta',int(statistics.median(y-x for x,y in zip(results['base'],results['windowlogical']))),sep='\t')
PY
