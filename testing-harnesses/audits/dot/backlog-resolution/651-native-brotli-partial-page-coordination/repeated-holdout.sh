#!/bin/bash
set -e
P="$1";W="$2";export ZEROS3_BACKLOG_651_PQ="$W/pq103-acquisition/fixtures" GOMAXPROCS=2 GOGC=90
for round in 0 1 2;do
 /tmp/zs-pqflight651.test -test.run '^TestBacklogParquetSamePageFlight651$' -test.v -test.timeout=15m > "$P/extra-holdout-$round.txt" 2>&1
done
python - "$P" <<'PY'
import pathlib,statistics,collections,re,sys
p=pathlib.Path(sys.argv[1]);r=collections.defaultdict(list)
for file in [p/'panel.txt']+sorted(p.glob('extra-holdout-*.txt')):
 for l in file.read_text().splitlines():
  if 'same_page_reference ' not in l:continue
  d=dict(re.findall(r'(\w+)=([^ ]+)',l))
  r[d['file'],d['workers'],d['profile'],d['arm']].append(d)
def us(s):
 for u,m in [('ms',1000),('µs',1),('ns',.001),('s',1e6)]:
  if s.endswith(u):return float(s[:-len(u)])*m
for k in sorted({x[:3] for x in r}):
 out=[]
 for arm in ('0','1'):
  xs=r[(*k,arm)];assert len(xs)==12,(k,arm,len(xs))
  out.append([statistics.median(us(x['cpu']) for x in xs)/1000,statistics.median(int(x['allocation']) for x in xs)/1e6,statistics.median(int(x['getter_calls']) for x in xs),statistics.median(us(x['wall']) for x in xs)/1000])
 print(k,'CPU ms/allocated MB/getter calls/wall ms',*[list(map(lambda v:round(v,4),x)) for x in out])
PY
