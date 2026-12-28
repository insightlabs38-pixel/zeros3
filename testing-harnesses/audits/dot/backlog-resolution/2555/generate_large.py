import pathlib,json,hashlib,struct,blosc2,numpy as np
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2nd2555-large');d.mkdir(exist_ok=True);path=d/'virtual-zero-large.b2nd'
shape=(65537,32768);chunks=(64,32768);blocks=(16,32768)
a=blosc2.zeros(shape,dtype=np.uint8,chunks=chunks,blocks=blocks,urlpath=str(path),mode='w',cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,typesize=1,nthreads=1,clevel=1))
b=path.read_bytes();h=struct.unpack_from('>I',b,11)[0];dsize=struct.unpack_from('>Q',b,39)[0];tr=struct.unpack_from('>I',b,len(b)-22)[0]
# Only selected metadata and a few producer points, not a 2GiB array allocation.
idx=blosc2.decompress2(b[h+dsize:len(b)-tr]);ids=struct.unpack('<'+'Q'*(len(idx)//8),idx);assert len(ids)==a.schunk.nchunks
assert tuple(a.shape)==shape
for i,j in ((0,0),(65536,32767),(32768,16384),(63,1234)):assert int(a[i,j])==0
# Prove the producer's physical records are zeros; virtual zero identifiers
# require no materialized decoded array. Physical repeated/zero chunks, if any,
# are verified one at a time by the independent external producer.
for k,v in enumerate(ids):
 if v>>63:assert v==0x8100000000000000
 else:
  q=a.schunk.get_chunk(k);assert blosc2.decompress2(q)==bytes(chunks[0]*chunks[1])
n=shape[0]*shape[1];hh=hashlib.sha256();zero=bytes(4<<20)
for off in range(0,n,len(zero)):hh.update(zero[:min(n-off,len(zero))])
(p/'large.json').write_text(json.dumps(dict(path=str(path),sha=hashlib.sha256(b).hexdigest(),shape=shape,logical=n,logicalSHA=hh.hexdigest(),fileBytes=len(b),physical=sum(v>>63==0 for v in ids),virtual=sum(v>>63!=0 for v in ids)),indent=1)+'\n')
print('actual huge producer shape',shape,'logical',n,'physical bytes',len(b),'virtual',sum(v>>63!=0 for v in ids))
