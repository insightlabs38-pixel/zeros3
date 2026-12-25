import re,statistics as s,collections,sys
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if m:=re.search(r'family=(\w+) size=(\d+) parity=(\d+) add=(\w+) rep=(\d+) width=(\d+) bytes=(\d+) wall=(\S+) ns_per_B=(\S+)',l):
  d[(m[1],int(m[2]),int(m[3]),m[4],int(m[6]))].append(float(m[9]))
med={k:s.median(v) for k,v in d.items()}
for size in [4096,65536,1048576]:
 for add in ['false','true']:
  for parity in [1,3,7]:
   base=[k for k in med if k[1:4]==(size,parity,add) and k[4]==0]
   print('size',size,'add',add,'parity',parity,'baseline',round(s.median(med[k] for k in base),4), 'speedups', {w:[round(s.median(med[k]/med[k[:4]+(w,)] for k in base),2),round(min(med[k]/med[k[:4]+(w,)] for k in base),2),round(max(med[k]/med[k[:4]+(w,)] for k in base),2)] for w in [16,32,64] if all(k[:4]+(w,) in med for k in base)})
