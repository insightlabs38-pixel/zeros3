import pathlib,json,hashlib,struct,numpy as np,blosc2
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2nd-nan2589');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
chunks=[]
for dt in ['<f4','<f8']:
 a=blosc2.nans((17,11),dtype=dt,chunks=(8,6),blocks=(4,3),cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,nthreads=1))
 b=a.schunk.get_chunk(0);assert b[31]>>4&7==2
 raw=blosc2.decompress2(b);name='physical-nan-'+dt[1:];path=d/(name+'.chunk');path.write_bytes(b)
 chunks.append(dict(name=name,path=str(path),sha=sha(b),plainSHA=sha(raw),bytes=len(b),plain=len(raw),unit=np.dtype(dt).itemsize))
 print(name,'actual synthesized codec bytes',len(b),'logical',len(raw),'raw bits',raw[:np.dtype(dt).itemsize].hex())
shape=(32769,16384);path=d/'huge-nan.b2nd';a=blosc2.nans(shape,dtype='<f4',chunks=(128,16384),blocks=(16,2048),cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,nthreads=1),storage=blosc2.Storage(urlpath=str(path),mode='w',contiguous=True))
y=blosc2.open(str(path),mode='r');point=y[-1:,-1:];assert np.isnan(point).all();pattern=point.tobytes();assert pattern==bytes.fromhex('0000c07f')
raw=path.read_bytes();h=struct.unpack_from('>i',raw,11)[0];data=struct.unpack_from('>q',raw,39)[0];i=h+data;tr=struct.unpack_from('>I',raw,len(raw)-22)[0];n=struct.unpack_from('<I',raw,i+12)[0];off=list(struct.unpack('<'+'Q'*(len(blosc2.decompress2(raw[i:i+n]))//8),blosc2.decompress2(raw[i:i+n])));assert all(o==0x8200000000000000 for o in off)
logical=shape[0]*shape[1]*4;digest=hashlib.sha256();buf=pattern*((4<<20)//4)
for pos in range(0,logical,len(buf)):digest.update(buf[:min(len(buf),logical-pos)])
r=dict(path=str(path),sha=sha(raw),fileBytes=len(raw),shape=list(shape),logical=logical,logicalSHA=digest.hexdigest(),virtual=len(off),rawPattern=pattern.hex())
(p/'fixtures.json').write_text(json.dumps(dict(chunks=chunks,huge=r),indent=2)+'\n')
print('actual huge virtual NaN frame',r)
