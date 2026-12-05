#!/usr/bin/env bash
# Run from experiment scratch root with variants/qualify and existing tmp/stock.test.
set -euo pipefail
: "${LR28_FIXTURES:?point to verified fixture root}"
export GOMAXPROCS=3
export LR28_FAMILY=nginx
unset LR28_MODEL_ONLY
out="$PWD/raw/composition";mkdir -p "$out"
(cd variants/qualify && go test -c -o "$out/qualified.test" .)
for i in 1 2 3;do
 if ((i%2));then order=(stock qualified);else order=(qualified stock);fi
 for v in "${order[@]}";do
   if [[ "$v" == stock ]];then bin="$PWD/tmp/stock.test";else bin="$out/qualified.test";fi
   "$bin" -test.run '^$' -test.bench '^BenchmarkLR28Native$' -test.benchtime=3x -test.count=1 -test.benchmem -test.cpu=3 > "$out/$i-$v.log"
 done
done
python3 - <<'PY'
from pathlib import Path
import csv,re,statistics
p=Path('raw/composition')
with (p/'summary.csv').open('w') as f:
    c=csv.writer(f,lineterminator="\n")
    c.writerow(('explicit','base_B','combined_B','base_allocs','combined_allocs','paired_median_elapsed_pct'))
    for mode in ('false','true'):
        k=re.compile(r'BenchmarkLR28Native/nginx/explicit-'+mode+r'-3\s+3\s+([0-9.]+) ns/op.*?([0-9]+) B/op\s+([0-9]+) allocs/op')
        names=['stock','qualified'];data=[]
        for name in names:
            data.append([list(map(float,k.search((p/f'{i}-{name}.log').read_text()).groups())) for i in (1,2,3)])
        b,a=data
        c.writerow((mode,*[int(statistics.median(x[j] for x in v)) for j in (1,2) for v in (b,a)],round(statistics.median(100*(q[0]/s[0]-1) for s,q in zip(b,a)),2)))
PY
