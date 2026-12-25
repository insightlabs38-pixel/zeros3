import re,collections,statistics as s,sys
def ms(v):
 for u,k in [('ns',1e-6),('µs',.001),('ms',1),('s',1000)]:
  if v.endswith(u):return float(v[:-len(u)])*k
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if m:=re.search(r'family=(\w+) m=(\d+) slice=(\d+) rep=(\d+) width=(\d+) native_pack_bytes=(\d+) encode=(\S+) recover=(\S+) encode_alloc=(\d+)',l):
  d[(m[1],int(m[2]),int(m[3]),int(m[5]))].append((ms(m[7]),ms(m[8]),int(m[9]),int(m[6])))
med={k:tuple(s.median(x) for x in zip(*v)) for k,v in d.items()}
for m in [2,4]:
 for sl in [16384,65536]:
  for w in [32,64]:
   keys=[k for k in med if k[1:]==(m,sl,0)]
   a=[med[k][0]/med[k[:3]+(w,)][0] for k in keys];b=[med[k][1]/med[k[:3]+(w,)][1] for k in keys]
   print(m,sl,w,'encode med/min/max',[round(s.median(a),3),round(min(a),3),round(max(a),3)],'recover med/min/max',[round(s.median(b),3),round(min(b),3),round(max(b),3)])
for k,v in med.items():
 if k[3]==0:
  print(k[:3],'stock ms',round(v[0],3),round(v[1],3),'vector64 ms',*[round(a,3) for a in med[k[:3]+(64,)][:2]])
