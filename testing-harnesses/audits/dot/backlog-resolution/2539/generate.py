import pathlib,json,hashlib,struct,shutil,os,collections
import blosc2,numpy as np,msgpack
from scipy.io import netcdf_file
p=pathlib.Path(__file__).parent
out=pathlib.Path('/workspace/scratch/59970b1bf780/zs-sframe2539');out.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
air=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc')
assert sha(air.read_bytes())=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:a=np.ascontiguousarray(f.variables['air'].data[:128],dtype='<i2')
sift=pathlib.Path('/tmp/zs-resume/studies/2337/fixtures/base.bin').read_bytes();assert sha(sift)=='14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72'
b=np.frombuffer(sift,dtype='<f4').reshape(-1,128)[:4096].copy()
def manifest(path):
 files=[path] if path.is_file() else sorted(x for x in path.iterdir() if x.is_file() and x.name!='.b2lock')
 return {x.name if path.is_dir() else 'frame':dict(bytes=x.stat().st_size,sha=sha(x.read_bytes()),allocated=x.stat().st_blocks*512) for x in files}
def index(path,arr):
 hfile=path/'chunks.b2frame' if path.is_dir() else path;v=hfile.read_bytes()
 h=struct.unpack_from('>I',v,11)[0];d=struct.unpack_from('>Q',v,39)[0];hp=msgpack.unpackb(v[:h],raw=False,strict_map_key=False)
 assert hp[3][1]==('\x01' if path.is_dir() else '\x00')
 start=h if path.is_dir() else h+d;tr=struct.unpack_from('>I',v,len(v)-22)[0]
 raw=blosc2.decompress2(v[start:len(v)-tr]);offs=struct.unpack('<'+'Q'*(len(raw)//8),raw);assert len(offs)==arr.schunk.nchunks
 physical=[];virtual=collections.Counter()
 for i,o in enumerate(offs):
  if o>>63:virtual[hex(o)]+=1;continue
  if path.is_dir():
   f=path/f'{o:08X}.chunk';z=f.read_bytes();assert z==arr.schunk.get_chunk(i)
  else:
   at=h+o;size=struct.unpack_from('<I',v,at+12)[0];z=v[at:at+size];assert z==arr.schunk.get_chunk(i)
  physical.append((i,o,sha(z),len(z)))
 return dict(header=h,index=len(v)-tr-start,trailer=tr,offsets=list(offs),physical=physical,virtual=dict(virtual),totalbytes=d)
def snapshot(path,dest):
 if path.is_dir():shutil.copytree(path,dest,ignore=shutil.ignore_patterns('.b2lock'))
 else:shutil.copyfile(path,dest)
rows=[]
for name,raw,chunks,blocks in [('air',a,(16,10,13),(4,5,13)),('sift',b,(128,128),(32,32)),('virtual-zero',np.zeros((65,29,31),dtype='<i2'),(16,10,11),(4,5,11))]:
 states=[raw.copy()]
 edit=raw.copy()
 edit[tuple(slice(1,min(n,3)) for n in raw.shape)]=17
 edit[tuple(n//2 for n in raw.shape)]=23
 states.append(edit)
 if name=='virtual-zero':states.append(raw.copy())
 for sparse in (False,True):
  mode='sparse' if sparse else 'contig';path=out/f'{name}-{mode}.work'
  x=blosc2.asarray(raw,chunks=chunks,blocks=blocks,urlpath=str(path),contiguous=not sparse,mode='w',cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=5,typesize=raw.dtype.itemsize,nthreads=1))
  prior=None
  for k,want in enumerate(states):
   if k==1:
    x[tuple(slice(1,min(n,3)) for n in raw.shape)]=17;x[tuple(n//2 for n in raw.shape)]=23
   if k==2:
    x[tuple(slice(1,min(n,3)) for n in raw.shape)]=0;x[tuple(n//2 for n in raw.shape)]=0
   y=blosc2.open(str(path),mode='r');assert np.array_equal(y[...],want)
   current=manifest(path);idx=index(path,y);dest=out/f'{name}-{mode}-{k}'
   snapshot(path,dest)
   changed=[n for n,v in current.items() if prior is None or prior.get(n,{}).get('sha')!=v['sha']]
   deleted=[] if prior is None else sorted(set(prior)-set(current))
   rr=dict(name=name,mode=mode,stage=k,path=str(dest),logical=sha(want.tobytes()),shape=list(raw.shape),dtype=str(raw.dtype),files=current,changed=changed,deleted=deleted,index=idx)
   rows.append(rr);print(name,mode,k,'files',len(current),'data',sum(v['bytes'] for v in current.values()),'allocated',sum(v['allocated'] for v in current.values()),'changed',len(changed),sum(current[n]['bytes'] for n in changed),'deleted',len(deleted),'virtual',idx['virtual'])
   prior=current
# Independently actual sparse SChunk insertion/reorder; index is not a filename sort.
p2=out/'sequence.work';values=[a.tobytes()[i*16384:(i+1)*16384] for i in range(8)]
s=blosc2.SChunk(chunksize=16384,data=b''.join(values),urlpath=str(p2),contiguous=False,mode='w',cparams=blosc2.CParams(codec=blosc2.Codec.BLOSCLZ,typesize=2,clevel=5,nthreads=1))
seq=[]
for k in range(3):
 if k==1:
  new=b.tobytes()[:16384];s.insert_data(2,new,True);values.insert(2,new)
 if k==2:
  order=[len(values)-1,*range(len(values)-1)];s.reorder_offsets(order);values=[values[i] for i in order]
 y=blosc2.open(str(p2),mode='r');assert y.nchunks==len(values)
 v=(p2/'chunks.b2frame').read_bytes();h=struct.unpack_from('>I',v,11)[0];tr=struct.unpack_from('>I',v,len(v)-22)[0];ids=struct.unpack('<'+'Q'*len(values),blosc2.decompress2(v[h:len(v)-tr]))
 files=manifest(p2)
 for i,o in enumerate(ids):
  q=(p2/f'{o:08X}.chunk').read_bytes();assert blosc2.decompress2(q)==values[i] and y.decompress_chunk(i)==values[i]
 dest=out/f'sequence-{k}';snapshot(p2,dest)
 seq.append(dict(stage=k,path=str(dest),ids=list(ids),files=files,logical=[sha(z) for z in values]))
 print('sequence',k,'logical ids',ids,'physical files',len(files),'index bytes',files['chunks.b2frame']['bytes'])
(p/'fixtures.json').write_text(json.dumps(dict(producer=blosc2.__version__,rows=rows,sequence=seq),separators=(',',':'))+'\n')
