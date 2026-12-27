import pathlib,hashlib,json,zlib,struct,numpy as np,h5py,numcodecs
p=pathlib.Path(__file__).parent;q=p.parent/'2117';fix=json.loads((q/'fixture.json').read_text());b=(q/'actual.h5').read_bytes();assert hashlib.sha256(b).hexdigest()==fix['source_sha256']
catalog=json.loads((q/'native-catalog.json').read_text())['refs'];rows=[]
def sha(x):return hashlib.sha256(x).hexdigest()
with h5py.File(q/'actual.h5','r') as f:
 for name in ['gzip','shuffle','sparse']:
  a=f[name];shape=a.chunks
  for i in range(a.id.get_num_chunks()):
   info=a.id.get_chunk_info(i);off=info.chunk_offset;idx='.'.join(str(x//n) for x,n in zip(off,shape));r=catalog[name+'/'+idx];stored=b[r[1]:r[1]+r[2]]
   mask,code=a.id.read_direct_chunk(off);assert mask==0 and stored==code
   raw=zlib.decompress(stored);assert len(raw)==np.prod(shape)*a.dtype.itemsize
   plain=bytes(numcodecs.Shuffle(elementsize=a.dtype.itemsize).decode(raw)) if name=='shuffle' else raw
   decoded=np.frombuffer(plain,dtype=a.dtype).reshape(shape);sel=tuple(slice(x,min(x+n,m)) for x,n,m in zip(off,shape,a.shape));local=tuple(slice(0,s.stop-s.start) for s in sel)
   assert np.array_equal(decoded[local],a[sel])
   rows.append({'name':name+'/'+idx,'offset':r[1],'size':r[2],'shuffle':a.dtype.itemsize if name=='shuffle' else 0,'plain_bytes':len(plain),'plain_sha256':sha(plain)})
(p/'geometry.json').write_text(json.dumps(rows,indent=2)+'\n');print('actual filtered chunks',len(rows),'all exact h5py physical/NumCodecs decoded and logical selected cells')
