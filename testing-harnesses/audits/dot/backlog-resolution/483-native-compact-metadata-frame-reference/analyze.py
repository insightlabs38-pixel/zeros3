import re,statistics,collections,sys
d=collections.defaultdict(list)
def ms(x):
 for u,k in [('ns',1e-6),('µs',.001),('ms',1),('s',1000)]:
  if x.endswith(u):return float(x[:-len(u)])*k
for l in open(sys.argv[1]):
 if m:=re.search(r'RUN   TestBacklogManifestGroup483/(\w+)',l): f=m[1]
 if 'native_manifest_bytes=' in l: print(f,l.strip().split(': ',1)[-1])
 if m:=re.search(r'group=(\d+) level=(\d+) rep=(\d+) transpose=(\w+) priced=(\d+) decoded_raw=(\d+) encode=(\S+) decode=(\S+)',l):
  d[(f,int(m[1]),int(m[2]),m[4])].append((int(m[5]),int(m[6]),ms(m[7]),ms(m[8])))
for k,v in d.items():print(k, [round(statistics.median(x),3) for x in zip(*v)])
