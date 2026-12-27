import pathlib,hashlib,json,random,time
import numpy as np,blosc2
p=pathlib.Path(__file__).parent
# Generalize only dimension count and generic block-major transpose of the two independently validated readers.
a=(p.parent/'2502/experiment.py').read_text();a=a[:a.index('results=[]')].replace('assert dims==3 and fmt==0','assert dims==len(self.shape)==len(self.ch)==len(self.bl) and fmt==0');scope={'__file__':str(p.parent/'2502/experiment.py')};exec(a,scope);Reader=scope['Reader']
a=(p.parent/'2497/experiment.py').read_text();a=a[:a.index('results=[]')].replace('dims==len(shape)==len(chunks)==len(blocks)==3','dims==len(shape)==len(chunks)==len(blocks)').replace('.transpose(0,3,1,4,2,5)','.transpose(tuple(j for i in range(len(self.bg)) for j in (i,i+len(self.bg))))');scope={'__file__':str(p.parent/'2497/experiment.py')};exec(a,scope);View=scope['View'];sha=lambda b:hashlib.sha256(b).hexdigest();results=[]
for f in json.loads((p/'data/manifest.json').read_text()):
 path=p/'data'/f['file'];assert sha(path.read_bytes())==f['sha'];x=blosc2.open(str(path),mode='r');r=Reader(path);w=View(path);s=tuple(x.shape);nd=len(s);q=[('full',tuple((0,n) for n in s)),('point',tuple((n//2,n//2+1) for n in s)),('last',tuple((n-1,n) for n in s)),('row',((s[0]//2,s[0]//2+1),)+tuple((0,n) for n in s[1:])),('series',((0,s[0]),)+tuple((n//2,n//2+1) for n in s[1:])),('edge',tuple((max(0,n-max(1,n//11)),n) for n in s)),('region',tuple((n//3,min(n,n//3+max(1,n//15))) for n in s))];rng=random.Random(2504)
 for i in range(20):
  start=[rng.randrange(n) for n in s];width=[max(1,s[0]//400)]+[max(1,n//6) for n in s[1:]];q.append(('random-window',tuple((a,min(n,a+b)) for a,b,n in zip(start,width,s))))
 qs=[]
 for kind,sl in q:
  st=time.perf_counter();a,m=r.query(sl);t1=time.perf_counter()-st;st=time.perf_counter();b,wm=w.query(sl);t2=time.perf_counter()-st;ref=x[tuple(slice(lo,hi) for lo,hi in sl)];assert np.array_equal(a,ref) and np.array_equal(b,ref),(f['name'],kind,sl);h=sha(a.tobytes());assert h==sha(b.tobytes());qs.append(dict(kind=kind,slices=sl,sha=h,block=m,whole=wm,block_wall_ms=t1*1e3,whole_wall_ms=t2*1e3))
 assert qs[0]['sha']==f['logical'];r.f.close();w.file.close();results.append(dict(name=f['name'],metadata=r.meta,queries=qs));print(f['name'],'ndim',nd,'meta',r.meta,'point/last/row/series/edge block/whole',*[f"{z['block']['physical_bytes']}/{z['whole']['data_read']}" for z in qs[1:6]],'random median',int(np.median([z['block']['physical_bytes'] for z in qs[7:]])),int(np.median([z['whole']['data_read'] for z in qs[7:]])))
(p/'results.json').write_text(json.dumps(dict(blosc2=blosc2.__version__,numpy=np.__version__,results=results),indent=2)+'\n')
