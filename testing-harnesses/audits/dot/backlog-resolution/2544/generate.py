import json,pathlib,hashlib,numpy as np,blosc2,struct,msgpack,random
from scipy.io import netcdf_file
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2-meta2544');d.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
air=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc');assert sha(air.read_bytes())=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:a=np.ascontiguousarray(f.variables['air'].data[:65],dtype='<i2')
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(source)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
rows=[]
for name,meta,vl,ch,bl in [('multi',{'coordinate':[1,2,3],'source':{'sha':sha(air.read_bytes())}}, {'provenance':{'run':1}},(17,10,13),(5,5,7)),('large-header',{'source_excerpt':source[:16384],'shape_note':list(a.shape)}, {'source_blob':source[16384:65536]},(16,10,13),(4,5,7))]:
 path=d/f'{name}.b2nd';x=blosc2.asarray(a,chunks=ch,blocks=bl,urlpath=str(path),mode='w',meta=meta,cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,typesize=2,clevel=5,nthreads=1))
 for k,v in vl.items():x.vlmeta[k]=v
 y=blosc2.open(str(path),mode='r');assert np.array_equal(y[...],a)
 for k,v in meta.items():assert y.meta[k]==v
 for k,v in vl.items():assert y.vlmeta[k]==v
 raw=path.read_bytes();hlen=struct.unpack_from('>I',raw,11)[0];tr=struct.unpack_from('>I',raw,len(raw)-22)[0];h=msgpack.unpackb(raw[:hlen],raw=False,strict_map_key=False)
 queries=[];q=[('full',tuple((0,n) for n in a.shape)),('point',tuple((n//2,n//2+1) for n in a.shape))]
 rng=random.Random(2544)
 for _ in range(12):q.append(('random',tuple((lo,min(n,lo+max(1,n//8)))for n in a.shape for lo in [rng.randrange(n)])))
 for kind,sel in q:queries.append(dict(kind=kind,slices=sel,sha=sha(np.ascontiguousarray(y[tuple(slice(lo,hi) for lo,hi in sel)]).tobytes())))
 rows.append(dict(name=name,path=str(path),sha=sha(raw),queries=queries,header=hlen,trailer=tr,metalayers=h[-1][1]))
 print(name,'header',hlen,'trailer',tr,'index',h[-1][1],'queries',len(queries))
for r in json.loads((p.parent/'2537/fixtures.json').read_text()):
 if r['name'] in ('map-old','asarray-zeros'):rows.append(r)
(p/'fixtures.json').write_text(json.dumps(rows,separators=(',',':'))+'\n')
