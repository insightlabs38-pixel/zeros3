import pathlib,statistics,sys
q=pathlib.Path(sys.argv[1])
d={}
for p in q.glob('paired-*-*.dll-*.txt'):
 # names contain hyphens; parse from right, not package naming.
 _,rot,tail=p.stem.split('-',2);name,arm=tail.rsplit('-',1)
 lines=[]
 for l in p.read_text().splitlines():
  if 'full1182 file=' in l:lines.append(dict(x.split('=',1) for x in l.split('full1182 ',1)[1].split()))
 assert len(lines)==2,(p,len(lines))
 assert (p.with_suffix('.exit')).read_text().strip()=='0'
 d[int(rot),name,arm]=lines
assert len(d)==40,len(d)
for name in sorted({k[1] for k in d}):
 results=[]
 for rot in range(4):
  a,b=d[rot,name,'stock'],d[rot,name,'candidate']
  for x,y in zip(a,b):
   for f in ('meta','stream','geom','original','calls','bytes','source_sha'):assert x[f]==y[f],(name,rot,f)
  ratios=[sum(int(x[f]) for x in b)/sum(int(x[f]) for x in a) for f in ('cpu_ns','wall_ns')]
  results.append(ratios)
 print(name,'ratios',[[round(x,3) for x in v] for v in results],'med',*[round(statistics.median(v[i] for v in results),3) for i in range(2)],'wins',sum(v[0]<1 for v in results),'/4')
