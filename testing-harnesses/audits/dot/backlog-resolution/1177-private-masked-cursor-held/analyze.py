import sys,re,statistics as s
def load(file):
 receipts={};d={}
 for l in open(file):
  if 'masked1173 native_receipt' in l or 'masked1177 native_receipt' in l:
   a=dict(re.findall(r'(\w+)=([^ ]+)',l.strip()));receipts[a['name']]=(a['canonical'],a['source_calls'],a['source_bytes'],a['source_order'])
  elif 'masked1173 name=' in l or 'masked1177 name=' in l:
   a=dict(re.findall(r'(\w+)=([^ ]+)',l.strip()));d.setdefault(a['name'],[]).append([int(a[k]) for k in ('cpu','wall','hash_cpu','hash_wall','alloc')])
 return receipts,d
stock,a=load(sys.argv[1]);cand,b=load(sys.argv[2])
assert stock==cand and len(stock)==6, (stock,cand)
print('6 exact native canonical and source sequence receipts')
for k in sorted(a):
 assert len(a[k])==len(b[k])==3
 aa=[s.median(x[i] for x in a[k]) for i in range(5)];bb=[s.median(x[i] for x in b[k]) for i in range(5)]
 print(k,'unpaired medians ratios (CPU,wall,hashCPU,hashWall,alloc)',*[round(bb[i]/max(aa[i],1),3) for i in range(5)])
