from collections import defaultdict
from pathlib import Path
import re,statistics as st,sys
root=Path(sys.argv[1])
pat=re.compile(r'^BenchmarkMA100NativeManaged/(encode|decode)/([^\s]+)\s+\d+\s+([0-9.]+)\s+ns/op\s+([0-9.]+)\s+B/op\s+([0-9.]+)\s+allocs/op')
samples=defaultdict(list)
for fn in root.glob('*/*.log'):
 s=fn.read_text()
 assert '\nPASS\n' in s,fn
 for l in s.splitlines():
  m=pat.match(l)
  if m:
   op,f,n,b,a=m.groups()
   samples[op,re.sub(r'-1$','',f),fn.parent.name].append(tuple(map(float,(n,b,a))))
print('operation\tfixture\tvariant\tns_op\tmin_ns\tmax_ns\tbytes_op\tallocs_op\ttime_vs_base\tsaved_B\tsaved_allocs')
med=st.median
for (op,f,mode),v in sorted(samples.items()):
 b=samples[op,f,'base']
 assert len(v)==len(b)==5,(op,f,mode,len(v))
 n,m,a=zip(*v);p,q,r=zip(*b)
 print(f'{op}\t{f}\t{mode}\t{med(n):.0f}\t{min(n):.0f}\t{max(n):.0f}\t{med(m):.0f}\t{med(a):.0f}\t{med(n)/med(p):.3f}\t{med(q)-med(m):.0f}\t{med(r)-med(a):.0f}')
