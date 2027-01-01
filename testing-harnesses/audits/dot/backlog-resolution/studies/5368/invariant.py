import pathlib,json,hashlib,struct,gzip,tarfile,numpy as np,zstandard as zstd
out=pathlib.Path(__file__).parent/'out';base=out.parent.parent
def sha(b):return hashlib.sha256(b).hexdigest()
with tarfile.open('/tmp/zs-siftsmall5313.tgz') as z:
 b=z.extractfile('siftsmall_base.fvecs').read();d=struct.unpack('<i',b[:4])[0];sift=np.frombuffer(b,'<i4').reshape(-1,d+1)[:,1:].copy().view('<f4')
b=gzip.open('/tmp/zs-mnist5343/t10k-images-idx3-ubyte.gz','rb').read();magic,n,h,w=struct.unpack('>4I',b[:16]);assert magic==2051;mnist=np.frombuffer(b[16:],np.uint8).reshape(n,h*w).astype('<f4')
datasets=[('sift',sift),('mnist',mnist)]
catalog=json.loads((base/'5311/out/oracle.json').read_text())
for f in catalog['fixtures']:
 if f['label']!='base':continue
 b=(pathlib.Path('/tmp/zs-vector-dist5311')/f['name']).read_bytes();assert sha(b)==f['sha256']
 datasets.append((f['family'],np.frombuffer(b,'<f4').reshape(f['rows'],f['dim'])))
def bits(v):return np.unpackbits(np.ascontiguousarray(v,dtype='<f4').view(np.uint8).reshape(len(v),-1),axis=1,bitorder='little')
def packed(v):return np.packbits(v,axis=-1,bitorder='little')
def unpack_wire(b,n,width):
 if b[0]==0:
  assert len(b)==1+n*(width//8);return np.unpackbits(np.frombuffer(b[1:],np.uint8).reshape(n,width//8),axis=1,bitorder='little')
 assert b[0]==1;w=width//8;at=1
 mask=np.unpackbits(np.frombuffer(b[at:at+w],np.uint8),bitorder='little').astype(bool);at+=w
 value=np.unpackbits(np.frombuffer(b[at:at+w],np.uint8),bitorder='little');at+=w
 fl=(n+7)//8;good=np.unpackbits(np.frombuffer(b[at:at+fl],np.uint8),bitorder='little')[:n].astype(bool);at+=fl
 count=int(good.sum());var=int((~mask).sum());cw=(var+7)//8
 compact=np.frombuffer(b[at:at+count*cw],np.uint8).reshape(count,cw);at+=count*cw
 raw=np.frombuffer(b[at:],np.uint8).reshape(n-count,w);assert len(b)==at+(n-count)*w
 decoded=np.empty((n,width),np.uint8);decoded[~good]=np.unpackbits(raw,axis=1,count=width,bitorder='little')
 ids=np.flatnonzero(good)
 decoded[np.ix_(ids,np.flatnonzero(mask))]=value[mask]
 decoded[np.ix_(ids,np.flatnonzero(~mask))]=np.unpackbits(compact,axis=1,count=var,bitorder='little')
 return decoded
def codec(train,x,threshold):
 n,width=x.shape
 mean=train.mean(axis=0);mask=np.maximum(mean,1-mean)>=threshold;value=(mean>=.5)&mask
 good=np.all(x[:,mask]==value[mask],axis=1)
 compact=packed(x[good][:,~mask]);raw=packed(x[~good])
 metadata=packed(mask).tobytes()+packed(value).tobytes()
 flags=packed(good).tobytes()
 body=flags+compact.tobytes()+raw.tobytes()
 if len(metadata)+len(body)+1>=n*(width//8)+1:wire=b'\0'+packed(x).tobytes();accepted=0
 else:wire=b'\1'+metadata+body;accepted=int(good.sum())
 assert np.array_equal(unpack_wire(wire,n,width),x)
 return wire,accepted,int(mask.sum()),len(metadata)
def stock(x):
 a=x.astype(np.uint8);return a.tobytes()if np.array_equal(a.astype('<f4').view('<u4'),x.view('<u4'))else x.tobytes()
z=zstd.ZstdCompressor(level=3);res=[]
for name,raw in datasets:
 raw=raw[:2048].copy();split=len(raw)//4;train,held=raw[:split],raw[split:]
 for size in (64,256):
  orig=[stock(held[i:i+size])for i in range(0,len(held),size)]
  for stripe in (16,64,held.shape[1]):
   for rule in ('local100','train80','train95','train100'):
    data=[];accepted=maskbits=meta=slots=0
    for start in range(0,len(held),size):
     group=held[start:start+size];w=[]
     for j in range(0,held.shape[1],stripe):
      x=bits(group[:,j:j+stripe]);tr=x if rule=='local100'else bits(train[:,j:j+stripe])
      enc,a,m,h=codec(tr,x,1 if rule=='local100'else int(rule[5:])/100)
      w.append(enc);accepted+=a;maskbits+=m;meta+=h;slots+=len(group)
     data.append(b''.join(w))
    res.append(dict(name=name,rows=len(held),dim=held.shape[1],stock_sha=sha(held.tobytes()),train_sha=sha(train.tobytes()),block=size,stripe=stripe,rule=rule,stock=sum(map(len,orig)),stock_zstd=sum(len(z.compress(x))for x in orig),candidate=sum(map(len,data)),candidate_zstd=sum(len(z.compress(x))for x in data),accepted=accepted,slots=slots,maskbits=maskbits,proposed_meta=meta))
  print(name,size,'exact',flush=True)
(out/'invariant.json').write_text(json.dumps(res,indent=2)+'\n')
