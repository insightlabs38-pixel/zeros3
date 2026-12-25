import re,statistics as s,collections,sys
def ms(x):
 for u,k in [('ns',1e-6),('µs',.001),('ms',1),('s',1000)]:
  if x.endswith(u):return float(x[:-len(u)])*k
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if m:=re.search(r'RUN   TestBacklogMetaFrame499/(\S+)',l):f=m[1]
 if 'native_record_charge=' in l:print(f,l.strip())
 if m:=re.search(r'group=(\d+) pattern=(\w+) rep=(\d+) mode=(\d+) reads=(\d+) bytes_read_reference=(\d+) misses=(\d+) wall=(\S+) alloc=(\d+)',l):
  d[(f,m[1],m[2],m[4])].append((int(m[6]),int(m[7]),ms(m[8]),int(m[9])))
for k,v in d.items():print(k,[round(s.median(x),3) for x in zip(*v)])
