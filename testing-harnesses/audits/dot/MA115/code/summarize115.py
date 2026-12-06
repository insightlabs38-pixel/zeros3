from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
m=defaultdict(list)
for f in sorted(Path(sys.argv[1]).glob('*/*.log')):
 s=f.read_text()
 assert '\nPASS\n' in s,(f,s[-400:])
 for l in s.splitlines():
  p=re.match(r'^BenchmarkMA115(\w+)/(\S+)\s+\d+\s+([0-9.]+)\s+ns/op\s+(\d+)\s+B/op\s+(\d+)\s+allocs/op',l)
  if p:
   stage,obj,n,b,a=p.groups()
   m[stage,re.sub(r'-1$','',obj),f.parent.name].append((float(n),int(b),int(a)))
print('stage\tfixture\tmode\trepeats\tns_op\tmin_ns\tmax_ns\tb_op\tallocs_op\tns_ratio\tb_saved\tallocs_saved')
for (k,o,v),a in sorted(m.items()):
 b=m[k,o,'base']
 assert len(a)==len(b)==5,(k,o,v,len(a),len(b))
 n,p,r=zip(*a);bp=tuple(zip(*b))
 print(f'{k}\t{o}\t{v}\t{len(a)}\t{median(n):.0f}\t{min(n):.0f}\t{max(n):.0f}\t{median(p):.0f}\t{median(r):.0f}\t{median(n)/median(bp[0]):.4f}\t{median(bp[1])-median(p):.0f}\t{median(bp[2])-median(r):.0f}')
