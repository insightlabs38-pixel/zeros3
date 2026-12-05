"""Generate compact paired receipts; reject missing/interchanged cases."""
import collections,csv,re,statistics,sys
from pathlib import Path
raw=Path(sys.argv[1])
for kind in sys.argv[2:]:
 if kind not in {'meta','native','origins','layout'}: raise ValueError(kind)
 cases=collections.defaultdict(dict)
 for p in sorted((raw/kind).glob('*.log')):
  k=p.stem.split('.')
  if len(k)==2 and kind=='origins':v,i,l=kind,*k
  elif len(k)==3 and k[1].isdigit():v,i,l=k
  else:continue
  data=p.read_text()
  if '\nPASS\n' not in data:raise ValueError(p)
  for ln in data.splitlines():
   if not ln.startswith('Benchmark'):continue
   label,n,*rem=ln.split(); measures=dict(zip(rem[1::2],rem[::2]))
   cases[v,label][int(i),l]=measures
 with (raw/(kind+'-summary.csv')).open('w') as f:
  w=csv.writer(f); w.writerow(['variant','case','unit','stock_repeats','candidate_repeats','median_paired_ratio'])
  for (variant,label),scores in sorted(cases.items()):
   for unit in scores[1,'stock']:
    x,y=[[float(scores[i,v][unit]) for i in (1,2,3)] for v in ('stock',variant)]
    w.writerow([variant,label,unit,';'.join('%g'%v for v in x),';'.join('%g'%v for v in y),
        statistics.median(b/a for a,b in zip(x,y)) if min(x)>0 else ''])
