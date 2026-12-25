import re,statistics as s,collections,sys
d=collections.defaultdict(list)
def ms(x):
 for u,k in [('ns',1e-6),('µs',.001),('ms',1),('s',1000)]:
  if x.endswith(u):return float(x[:-len(u)])*k
for l in open(sys.argv[1]):
 if m:=re.search(r'RUN   TestBacklogMetaShape497/(\S+)',l):f=m[1]
 if 'native_packed_manifest_matches=' in l or 'native_manifest_bytes=' in l:print(f,l.strip())
 if m:=re.search(r'group=(\d+) level=(\d+) rep=(\d+) mode=(\d+) priced=(\d+) decoded_raw=(\d+) encode=(\S+) decode=(\S+)',l):
  d[(f,m[1],m[2],m[4])].append((int(m[5]),ms(m[7]),ms(m[8])))
for k,v in d.items():print(k,[round(s.median(x),3) for x in zip(*v)])
