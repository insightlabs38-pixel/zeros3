#!/usr/bin/env python3
from statistics import median
from pathlib import Path
from collections import defaultdict
import re,sys
p=Path(sys.argv[1]); modes=('windows','union','cover','whole','geometry')
ident={}; obs=defaultdict(list)
for log in sorted(list(p.glob('pin-*.log')) + list(p.glob('narrow-*.log'))):
 pin=log.stem.split('-')[-1]
 if not pin.isdigit():continue
 raw=log.read_text()
 if '\nPASS\n' not in raw:
  assert log.name.startswith('pin-') and raw.count('    --- FAIL: TestLR282NativeParquetBatch/') == 1
  assert '    --- FAIL: TestLR282NativeParquetBatch/har-561-zstd.parquet ' in raw
  assert 'synchronous Parquet Zstd frame budget' in raw
  assert raw.count('    --- PASS: TestLR282NativeParquetBatch/') == 3
 for l in raw.splitlines():
  if ' LR282 file=' not in l:continue
  d=dict(re.findall(r'(\w+)=(\S+)',l)); f=d['file']
  if 'input' in d:
   ident.setdefault(f,(d['input'],d['root'],d['sourceB']))
   assert ident[f]==(d['input'],d['root'],d['sourceB'])
   continue
  cell=(pin,f,d['shape'],int(d['n']),d['mode'])
  assert int(d['exact'])==cell[-2]
  obs[cell].append(tuple(int(d[k]) for k in ('cpuNS','allocB','calls','reconstructedLogical')))
assert len(ident)==4
assert len(obs)==2*4*3*6*6 and all(len(v)==4 for v in obs.values())
print('pin\tfile\tshape\tn\toracle\twindowsCPU\tunionCPU\tcoverCPU\twholeCPU\tgeometryCPU\tgeoRelBest\tgeoRelWindows\tgeoHeapRel\tgeoCalls\tgeoDeliverB\tinputSHA\trootID')
for arm in sorted(obs):
 pin,f,shape,n,m=arm
 if m!='geometry':continue
 row={k:list(obs[arm[:-1]+(k,)]) for k in modes}
 row['windows']+=obs[arm[:-1]+('alias',)]
 reduced={k:[median(q) for q in zip(*v)] for k,v in row.items()}
 cpu={k:v[0] for k,v in reduced.items()}
 oracle=min((k for k in modes if k!='geometry'),key=cpu.get)
 g,w=reduced['geometry'],reduced['windows']
 print(pin,f,shape,n,oracle,*(round(cpu[k]) for k in modes),round(g[0]/cpu[oracle],5),round(g[0]/w[0],5),round(g[1]/w[1],5),int(g[2]),int(g[3]),*ident[f][:2],sep='\t')
