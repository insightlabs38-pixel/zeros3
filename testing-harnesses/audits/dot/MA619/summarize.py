from pathlib import Path
from statistics import median
import re,sys
print('pin\tshape\trules\troots\tlookups\tvariant\tbase_cpu_ns\talias_cpu_ns\tvariant_cpu_ns\tvariant_over_base\tvariant_over_alias\tindex_cpu_ns\tindex_alloc_B\tyield1_pass_over_alias')
for p in sorted(Path(sys.argv[1]).glob('pin-*.log')):
 t=p.read_text();assert t.endswith('PASS\n')
 rows=[dict(re.findall(r'(\w+)=(\w+)',l)) for l in t.splitlines() if 'MA619 shape=' in l]
 assert len(rows)==84
 for shape in ('ordinary','wide','dense'):
  d={}
  for a in ('base','alias','bucket','length'):
   q=[x for x in rows if x['shape']==shape and x['arm']==a];assert len(q)==7
   d[a]=(median(int(x['cpuNS']) for x in q),*[int(q[0][k]) for k in ('indexCPU','indexB','rules','roots','repeats')])
  b,s=d['base'][0],d['alias'][0]
  for c in ('bucket','length'):
   x,build,mem,nr,roots,n=d[c]
   vals=(p.stem,shape,nr,roots,roots*n,c,b,s,x,f'{x/b:.4f}',f'{x/s:.4f}',build,mem,f'{(x/n+build)/(s/n):.4f}')
   print('\t'.join(map(str,vals)))
