import csv,re,statistics,sys
from pathlib import Path
raw=Path(sys.argv[1]); group=sys.argv[2]
pattern=re.compile(r'^(Benchmark[^ ]+?)-\d+\s+\d+\s+(\S+) ns/op\s+(\S+) plain-B/op\s+(\S+) rebuilt-B/op\s+(\S+) unit-B/op\s+(\d+) B/op\s+(\d+) allocs/op',re.M)
def load(p):
 a={case:list(map(float,z)) for case,*z in pattern.findall(p.read_text())}
 if not a: raise ValueError(p)
 return a
def bundle(group):
 if group=='screen':
  for base,candidate in [('stock','requested'),('requested','ring'),('ring','sparse')]:
   yield base,candidate,lambda i,v:raw/group/f'{candidate}.{i}.{v}.log'
 elif group=='prefix':
  for base,candidate in [('requested','ring'),('ring','sparse')]:
   yield base,candidate,lambda i,v:raw/group/f'{i}.{v}.log'
 elif group=='compact24':
  yield 'ring','compact24',lambda i,v:raw/group/f'{i}.{v}.log'
o=csv.writer(sys.stdout,lineterminator='\n')
o.writerow(['baseline','variant','case','metric','base_median','candidate_median','paired_delta_pct','min_pct','max_pct','pairs_improved'])
for base,cand,path in bundle(group):
 a=[load(path(i,base)) for i in (1,2,3)]
 b=[load(path(i,cand)) for i in (1,2,3)]
 for case in a[0]:
  for j,m in enumerate(('ns/op','plain-B/op','rebuilt-B/op','unit-B/op','B/op','allocs/op')):
   x=[t[case][j] for t in a];y=[t[case][j] for t in b]
   z=[100*(q/p-1) for p,q in zip(x,y) if p]
   if not z: z=[0]*len(x)
   o.writerow([base,cand,case,m,statistics.median(x),statistics.median(y),round(statistics.median(z),5),round(min(z),5),round(max(z),5),sum(v<0 for v in z)])
