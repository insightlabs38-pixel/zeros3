from pathlib import Path
import sys
r=Path(sys.argv[1])
print('pin\tfamily\tarm\tsavings_pct\tdeferred\tremaining_logical\tremaining_records\tbytes_written\tfull_p95_worst_raw_ratio\trange_p95_worst_raw_ratio\traw_AA_full_spread\traw_AA_range_spread')
for p in sorted(r.glob('pin-*.log')):
 s=p.read_text();assert s.strip().endswith('PASS'),p
 maps={}
 for ln in s.splitlines():
  if 'LR308 family=' not in ln:continue
  a=dict(z.split('=',1) for z in ln.split('LR308 ',1)[1].split())
  assert a.pop('exact')=='true'
  f,arm=a.pop('family'),a.pop('arm')
  assert arm not in maps.setdefault(f,{})
  maps[f][arm]={k:int(v) for k,v in a.items()}
 assert set(maps)=={'curl','jq','nginx'}
 for f,v in sorted(maps.items()):
  assert set(v)=={'raw','raw-alias','min0','min10','min25','min50'}
  x,y=v['raw'],v['raw-alias']
  assert x['actualB']==y['actualB']
  full=min(x['fullP95NS'],y['fullP95NS']);part=min(x['rangeP95NS'],y['rangeP95NS'])
  for a,d in sorted(v.items()):
   print(p.stem,f,a,f'{100*(x["actualB"]-d["actualB"])/x["actualB"]:.4f}',d['deferred'],d['remainingLogical'],d['remainingRecords'],d['writtenB'],f'{d["fullP95NS"]/full:.3f}',f'{d["rangeP95NS"]/part:.3f}',f'{max(x["fullP95NS"],y["fullP95NS"])/full:.3f}',f'{max(x["rangeP95NS"],y["rangeP95NS"])/part:.3f}',sep='\t')
