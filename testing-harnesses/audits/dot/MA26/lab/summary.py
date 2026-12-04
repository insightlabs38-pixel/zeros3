from pathlib import Path
from statistics import median
from collections import defaultdict
import re,csv,sys
suffix=sys.argv[1]; baseline=sys.argv[2] if len(sys.argv)>2 else 'stock'
obs=defaultdict(dict)
for f in Path('raw').glob('*.'+suffix):
 arm,rep,_=f.name.split('.')
 data=f.read_text()
 assert '\nPASS\n' in data,f
 for l in data.splitlines():
  if not l.startswith('BenchmarkMA26'):continue
  name,_,ns,_,mem,_,a,*_=l.split()
  name=re.sub(r'-\d+$','',name)
  obs[arm,name][int(rep)]=tuple(map(float,(ns,mem,a)))
out=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
out.writerow('arm bench repeats median_ns median_B median_alloc paired_ns_delta_pct paired_B_delta_pct paired_alloc_delta_pct'.split())
for (arm,name),v in sorted(obs.items()):
 w=obs[baseline,name]
 assert len(v)==len(w)==5
 rows=[v[k] for k in sorted(v)]
 computed=[]
 for index in range(3):
  data=[100*(v[k][index]/w[k][index]-1) for k in v if w[k][index]!=0]
  computed.append(round(median(data),2) if data else 'NA')
 out.writerow([arm,name,len(v),*[median(x) for x in zip(*rows)],*computed])
