import collections,statistics,sys
def read(path):
 d=collections.defaultdict(dict);full={}
 for l in open(path):
  if 'owners1182 file=' in l:
   r=dict(x.split('=',1) for x in l.split('owners1182 ',1)[1].split());d[r['file'],r['mode'],int(r['rot'])][int(r['arm'])]=r
  if 'full1182 file=' in l:
   r=dict(x.split('=',1) for x in l.split('full1182 ',1)[1].split());full[r['file'],r['rot']]=r
 return d,full
c,fc=read(sys.argv[1]);s,fs=read(sys.argv[2])
assert len(fc)==len(fs)==10
for k in sorted(fc):
 for f in ('meta','stream','geom','original','calls','bytes','source_sha'):
  assert fc[k][f]==fs[k][f],(k,f)
print('10 complete exact independent native receipts')
for k in sorted(set((a,b) for a,b,c in c)):
 z=[v for (a,b,j),v in c.items() if (a,b)==k and len(v)==2]
 assert len(z)==12
 print('paired',*k,len(z),*[round(statistics.median(int(v[1][f])/max(1,int(v[0][f])) for v in z),3) for f in ('cpu_ns','wall_ns','alloc')],sum(int(v[1]['cpu_ns'])<int(v[0]['cpu_ns']) for v in z))
for k in sorted(set(a for a,b in fc)):
 print('whole unpaired',k,*[round(statistics.median(int(v[f]) for (a,j),v in fc.items() if a==k)/statistics.median(int(v[f]) for (a,j),v in fs.items() if a==k),3) for f in ('cpu_ns','wall_ns')])
