import json,pathlib,hashlib,shutil,struct,time
import numpy as np,blosc2,msgpack
from scipy.io import netcdf_file
d=pathlib.Path(__file__).parent
source=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc')
assert hashlib.sha256(source.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(source,'r',mmap=False) as f:original=np.ascontiguousarray(f.variables['air'].data,dtype='<i2')
target=original.copy();target[100:103,7:10,15:18]=17
cfg=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,nthreads=1,filters=[blosc2.Filter.NOFILTER]*5+[blosc2.Filter.SHUFFLE])
layouts=[('map',(64,25,53),(8,25,53)),('point',(512,5,5),(128,1,5))]
def snapshot(p,x,want):
 v=x[...];assert np.array_equal(v,want)
 raw=p.read_bytes();assert raw[2:10]==b'b2frame\0' and raw[10]==0xd2 and raw[15]==0xcf
 hdr=struct.unpack_from('>i',raw,11)[0];size=struct.unpack_from('>Q',raw,16)[0];assert size==len(raw) and hdr>=24
 h=msgpack.unpackb(raw[:hdr],raw=False,strict_map_key=False)
 chunks=[]
 for i in range(x.schunk.nchunks):
  c=x.schunk.get_chunk(i);off=raw.find(c,hdr)
  chunks.append({'i':i,'bytes':len(c),'sha256':hashlib.sha256(c).hexdigest(),'located_at':off})
 return {'file':p.name,'frame_bytes':len(raw),'frame_sha256':hashlib.sha256(raw).hexdigest(),'header_bytes':hdr,'header_sha256':hashlib.sha256(raw[:hdr]).hexdigest(),'header_repr':repr(h)[:2000],'logical_sha256':hashlib.sha256(v.tobytes()).hexdigest(),'chunks':chunks}
results=[]
for name,ch,bl in layouts:
 old=d/(name+'-v0.b2nd');new=d/(name+'-v1.b2nd')
 for p in [old,new]:
  if p.exists():p.unlink()
 x=blosc2.asarray(original,chunks=ch,blocks=bl,cparams=cfg,storage=blosc2.Storage(urlpath=str(old),mode='w',contiguous=True))
 a=snapshot(old,x,original);del x
 shutil.copy2(old,new)
 x=blosc2.open(str(new),mode='a');start=time.process_time();x[100:103,7:10,15:18]=target[100:103,7:10,15:18];cpu=time.process_time()-start
 b=snapshot(new,x,target);del x
 same=[(p,q) for p,q in zip(a['chunks'],b['chunks']) if p['sha256']==q['sha256']]
 changes=[q for p,q in zip(a['chunks'],b['chunks']) if p['sha256']!=q['sha256']]
 ar=old.read_bytes();br=new.read_bytes();fixed_same=sum(1 for i in range(0,max(len(ar),len(br)),65536) if ar[i:i+65536]==br[i:i+65536]);fixed_total=(max(len(ar),len(br))+65535)//65536
 # External independent slice controls via actual persisted object.
 y=blosc2.open(str(new),mode='r')
 for sl in [(slice(0,1),slice(None),slice(None)),(slice(None),slice(9,10),slice(17,18)),(slice(99,104),slice(6,11),slice(14,19))]:
  assert np.array_equal(y[sl],target[sl])
 results.append({'layout':name,'chunkshape':ch,'blockshape':bl,'before':a,'after':b,'changed_chunks':len(changes),'same_chunks':len(same),'same_chunk_payload_bytes':sum(p['bytes'] for p,q in same),'changed_chunk_payload_bytes':sum(q['bytes'] for q in changes),'fixed64k_equal_blocks':fixed_same,'fixed64k_total_blocks':fixed_total,'external_update_cpu':cpu})
 print(name,'frame',a['frame_bytes'],b['frame_bytes'],'chunks',len(same),len(changes),'same bytes',sum(p['bytes'] for p,q in same),'new bytes',sum(q['bytes'] for q in changes),'equal 64KiB blocks',fixed_same,fixed_total,'located',sum(q['located_at']>=0 for q in b['chunks']))
(d/'results.json').write_text(json.dumps({'blosc2':blosc2.__version__,'source_sha256':hashlib.sha256(source.read_bytes()).hexdigest(),'shape':original.shape,'dtype':str(original.dtype),'results':results},indent=2)+'\n')
