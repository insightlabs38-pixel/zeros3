import collections,statistics,re,sys
def ms(x):
 for u,k in [('ns',1e-6),('µs',.001),('ms',1),('s',1000)]:
  if x.endswith(u):return float(x[:-len(u)])*k
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if m:=re.search(r'lane=(\w+) fs_type=(\w+) count=(\d+) rep=(\d+) cap=(\d+) retained=(\d+) stage=(\S+) flush=(\S+) alloc=(\d+)',l):
  a,b=ms(m[7]),ms(m[8]);d[m[1],m[2],m[3],m[5]].append((a,b,a+b,int(m[9])))
for k,v in d.items():print(k,len(v),[round(statistics.median(a),3) for a in zip(*v)],'range total ms',round(min(x[2] for x in v),3),round(max(x[2] for x in v),3))
