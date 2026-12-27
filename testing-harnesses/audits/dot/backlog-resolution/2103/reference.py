import json,pathlib,hashlib,struct,shutil,time,random
import numpy as np,zarr,numcodecs,zstandard
base=pathlib.Path('/tmp/zs-resume/studies/2099');d=pathlib.Path(__file__).parent
fixture=json.loads((base/'fixture.json').read_text())
# A reference writer for ordinary valid source arrays, not native ZeroS3.
# Version 2 header, explicit no-split layout, legal uncompressed fallback.
def transform(raw,ts,shuffle):
 a=np.frombuffer(raw,dtype=np.uint8);n=len(a)//ts
 if shuffle==1 and ts>1:
  return a[:n*ts].reshape(n,ts).T.copy().tobytes()+raw[n*ts:]
 if shuffle==2 and n%8==0:
  b=a[:n*ts].reshape(n,ts)
  bits=np.unpackbits(b[:,:,None],axis=-1,bitorder='little')
  return np.packbits(bits.transpose(1,2,0),axis=-1,bitorder='little').tobytes()+raw[n*ts:]
 return raw
def frame(raw,ts,cname,shuffle,level,block):
 codec={'lz4':1,'zstd':4}[cname];n=len(raw)
 block=min(n,max(ts,block or 32768));block=max(ts,block//ts*ts);block=min(block,n)
 flags=(codec<<5)|16|({0:0,1:1,2:4}[shuffle])
 starts=[];payload=bytearray()
 nb=(n+block-1)//block
 for i in range(nb):
  starts.append(16+4*nb+len(payload));plain=transform(raw[i*block:min(n,(i+1)*block)],ts,shuffle)
  if cname=='lz4':
   enc=bytes(numcodecs.LZ4().encode(plain));assert struct.unpack_from('<I',enc)[0]==len(plain);enc=enc[4:]
  else:enc=zstandard.ZstdCompressor(level=max(1,level)).compress(plain)
  if len(enc)>=len(plain):enc=plain
  payload+=struct.pack('<I',len(enc))+enc
 total=16+4*nb+len(payload)
 if total>=16+n or level==0:return struct.pack('<BBBBIII',2,1,flags|2,ts,n,block,16+n)+raw
 return struct.pack('<BBBBIII',2,1,flags,ts,n,block,total)+struct.pack('<'+'I'*nb,*starts)+payload
results=[]
for name,entry in fixture['arrays'].items():
 meta=entry['metadata'];c=meta['compressor']
 if not c or c['id']!='blosc':continue
 src=base/'v2'/name;dst=d/'written'/name
 shutil.copytree(src,dst,dirs_exist_ok=True)
 orig,new,rawbytes=0,0,0;frames=0;start=time.process_time()
 for p in sorted(src.rglob('*')):
  if not p.is_file() or p.name.startswith('.'):continue
  b=p.read_bytes();raw=bytes(numcodecs.Blosc().decode(b));ts=b[3]
  out=frame(raw,ts,c['cname'],c['shuffle'],c['clevel'],c['blocksize'])
  assert bytes(numcodecs.Blosc().decode(out))==raw
  (dst/p.relative_to(src)).write_bytes(out)
  orig+=len(b);new+=len(out);rawbytes+=len(raw);frames+=1
 arr=zarr.open_array(str(dst),mode='r');v=arr[...];logical=np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes()
 digest=hashlib.sha256(logical).hexdigest();assert digest==entry['logical_sha256']
 results.append(dict(name=name,frames=frames,raw=rawbytes,original=orig,reference=new,ratio=new/orig,python_cpu_seconds=time.process_time()-start,logical_sha256=digest))
randombytes=random.Random(2103).randbytes(32768)
for cname in ['lz4','zstd']:
 for sh in [0,1,2]:
  for raw in [randombytes,b'\0'*32768,bytes(range(256))*128,randombytes[:32764]]:
   enc=frame(raw,4,cname,sh,3,32768);assert bytes(numcodecs.Blosc().decode(enc))==raw
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
for x in results: print(x['name'],x['frames'],x['original'],x['reference'],round(x['ratio'],3),'external exact')
print('all ordinary 24 synthetic writer controls exact')
