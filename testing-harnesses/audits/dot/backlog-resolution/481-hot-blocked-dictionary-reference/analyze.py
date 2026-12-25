import re,statistics,collections,sys
s=collections.defaultdict(list)
def ms(x):
 for u,k in [('ns',1e-6),('µs',.001),('ms',1),('s',1000)]:
  if x.endswith(u):return float(x[:-len(u)])*k
for l in open(sys.argv[1]):
 if m:=re.search(r'family=(.*?) sample_size=(\d+) .*records=(\d+)',l): f=tuple(m.groups())
 if m:=re.search(r'mode=(\d+) rep=(\d+) calls=(\d+) pack=(\d+) raw_dict_payload=(\d+) encode=(\S+) verify=(\S+)',l):
  s[f,int(m[1])].append((int(m[3]),int(m[4]),int(m[5]),ms(m[6]),ms(m[7])))
for f in dict.fromkeys(k[0] for k in s):
 print(f)
 for a in range(3):
  v=s[f,a];print(a,len(v),[round(statistics.median(x),3) for x in zip(*v)])
