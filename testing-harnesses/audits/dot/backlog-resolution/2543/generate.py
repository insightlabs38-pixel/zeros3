import pathlib,json,hashlib,numpy as np,blosc2,math,random
from scipy.io import netcdf_file
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2nd2543');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
air=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc');assert sha(air.read_bytes())=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:a=np.ascontiguousarray(f.variables['air'].data[:65],dtype='<i2')
sift=pathlib.Path('/tmp/zs-resume/studies/2337/fixtures/base.bin').read_bytes();assert sha(sift)=='14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72'
real=np.frombuffer(sift,dtype='<f4')
complexa=np.asarray(np.fft.rfft(a[:5].astype(np.float32),axis=-1),dtype='>c8')
families=[('big-endian',a[0,:17,:19].astype('>i2'),(8,9),(3,3)),('rank1',real[:513],(127,),(17,)),('rank4',a.ravel()[:5*7*9*11].reshape(5,7,9,11),(3,4,5,6),(2,2,3,3)),('rank8',a.ravel()[:256].reshape((2,)*8),(2,)*8,(1,2)*4),('empty',np.empty((0,5),dtype='<f4'),(4,5),(2,5)),('scalar',np.array(a[3,4,5],dtype='<i2'),(),()),('complex-be',complexa,(3,9,13),(1,3,5)),('bool',a[0]>a[1],(7,13),(2,5)),('float16',a[0].astype('<f2'),(7,13),(2,5))]
rows=[]
def add(name,path,x):
 shape=tuple(x.shape);q=[('full',tuple((0,n) for n in shape))]
 if all(shape):
  q.append(('point',tuple((n//2,n//2+1) for n in shape)))
  rng=random.Random(2543)
  for i in range(8):
   q.append(('random',tuple((lo,min(n,lo+max(1,n//3))) for n in shape for lo in [rng.randrange(n)])))
 queries=[]
 for kind,sel in q:
  a=x[tuple(slice(lo,hi) for lo,hi in sel)] if shape else x[...]
  queries.append(dict(kind=kind,slices=sel,sha=sha(np.ascontiguousarray(a).tobytes())))
 rows.append(dict(name=name,path=str(path),sha=sha(path.read_bytes()),queries=queries,dtype=str(x.dtype),shape=shape));print(name,shape,x.dtype,'queries',len(queries),'frame',path.stat().st_size)
for name,b,ch,bl in families:
 path=d/f'{name}.b2nd'
 x=blosc2.asarray(b,chunks=ch,blocks=bl,urlpath=str(path),mode='w',cparams=blosc2.CParams(codec=blosc2.Codec.BLOSCLZ,typesize=b.dtype.itemsize,clevel=5,nthreads=1))
 y=blosc2.open(str(path),mode='r');assert y[...].tobytes()==b.tobytes();add(name,path,y)
for r in json.loads((p.parent/'2495/fixtures.json').read_text()):
 if r['name'] in ('full-repeated','full-nan','asarray-repeated','asarray-nan'):
  path=pathlib.Path(r['path']);assert sha(path.read_bytes())==r['sha'];add(r['name'],path,blosc2.open(str(path),mode='r'))
(p/'fixtures.json').write_text(json.dumps(rows,separators=(',',':'))+'\n')
