import json,hashlib,pathlib,struct,collections
import blosc2,numpy as np
from scipy.io import netcdf_file
p=pathlib.Path(__file__).parent
sha=lambda b:hashlib.sha256(b).hexdigest()
air=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc')
assert sha(air.read_bytes())=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:
 a=np.ascontiguousarray(f.variables['air'].data[:65],dtype='<i2')
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(source)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
sift=pathlib.Path('/tmp/zs-resume/studies/2337/fixtures/base.bin').read_bytes();assert sha(sift)=='14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72'
rows=[];packet=bytearray()
families={'air-int16':(a.tobytes(),2),'air-float32':(a.astype('<f4').tobytes(),4),'go-source':(source[:231004],1),'sift-bytes':(sift[:114692],1)}
for name,(body,ts) in families.items():
 for mode in (blosc2.Filter.NOFILTER,blosc2.Filter.SHUFFLE,blosc2.Filter.BITSHUFFLE):
  for split in (blosc2.SplitMode.ALWAYS_SPLIT,blosc2.SplitMode.NEVER_SPLIT):
   for bs in (8192,32768):
    for level in (1,9):
     c=blosc2.compress2(body,cparams=blosc2.CParams(codec=blosc2.Codec.BLOSCLZ,clevel=level,typesize=ts,blocksize=bs,nthreads=1,splitmode=split,filters=[blosc2.Filter.NOFILTER]*5+[mode]))
     assert blosc2.decompress2(c)==body
     h=c[:32];n,bsize,cb=struct.unpack_from('<III',c,4);sp=(h[31]>>4)&7;nb=(n+bsize-1)//bsize
     if not sp and not h[2]&2:
      off=struct.unpack_from('<'+'I'*nb,c,32);so=sorted(off);end=dict(zip(so,so[1:]+[len(c)]))
     for k in sorted({0,nb//2,nb-1}):
      want=body[k*bsize:min(n,(k+1)*bsize)]
      q=c[32:] if sp else c[32+k*bsize:32+k*bsize+len(want)] if h[2]&2 else c[off[k]:end[off[k]]]
      streams=0
      if not sp and not h[2]&2:
       streams=ts if not h[2]&16 and len(want)==bsize else 1
      rows.append(dict(frame=name,chunk=0,block=k,header=h.hex(),payloadOffset=len(packet),payloadBytes=len(q),plainBytes=len(want),streams=streams,special=sp,codec=h[2]>>5,virtual=False,sha=sha(want)))
      packet.extend(q)
(p/'payload.bin').write_bytes(packet);(p/'fixtures.json').write_text(json.dumps(dict(payload=str(p/'payload.bin'),payloadSHA=sha(packet),rows=rows,sources={k:sha(b) for k,(b,t) in families.items()}),separators=(',',':'))+'\n')
print('actual producer',blosc2.__version__,blosc2.VERSION_STRING,'selected',len(rows),'payload',len(packet),'families',collections.Counter(r['frame'] for r in rows))
