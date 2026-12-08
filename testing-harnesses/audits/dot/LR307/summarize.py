from pathlib import Path
import sys
r=Path(sys.argv[1])
print('pin\tfamily\tarm\tsaving_pct\tshare_of_stock_saving_pct\tbytes_written\thot_compressed_rows\tfull_p95_ratio\trange_p95_ratio\tapply_wall_ns')
for p in sorted(r.glob('pin-*.log')):
 s=p.read_text();assert s.strip().endswith('PASS'),p
 by={}
 for l in s.splitlines():
  if 'LR307 family=' not in l: continue
  x=dict(v.split('=',1) for v in l.split('LR307 ',1)[1].split())
  assert x.pop('exact')=='true'
  f,a=x.pop('family'),x.pop('arm')
  assert a not in by.setdefault(f,{});by[f][a]=dict((k,int(v))for k,v in x.items())
 assert set(by)=={'curl','nginx','jq'}
 for f,arms in sorted(by.items()):
  assert set(arms)=={'raw','selective-cold','selective-raw-hot'},(p,f,arms.keys())
  raw=arms['raw']
  stock=raw['actualB']-arms['selective-cold']['actualB']
  assert stock>0
  assert arms['selective-raw-hot']['hotCompressed']==0
  for a,d in sorted(arms.items()):
   saving=raw['actualB']-d['actualB']
   print(p.stem,f,a,f'{100*saving/raw["actualB"]:.3f}',f'{100*saving/stock:.3f}',d['writtenB'],d['hotCompressed'],f'{d["fullP95NS"]/raw["fullP95NS"]:.3f}',f'{d["rangeP95NS"]/raw["rangeP95NS"]:.3f}',d['applyNS'],sep='\t')
