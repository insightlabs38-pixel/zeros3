import pathlib,json,hashlib,struct,base64,tempfile
import numpy as np,zarr
d=pathlib.Path(__file__).parent;t=np.asarray(zarr.open_array('/tmp/zs-resume/studies/1937/data/t5-zstd-base',mode='r')[:]).ravel()[:32768].reshape(1024,32);ll=np.asarray(zarr.open_array('/tmp/zs-resume/studies/1937/data/llama-raw',mode='r')[:]).ravel()[:32768].reshape(1024,32)
source={'tree':'019c88bb-1111-7777-8888-111111111111','generation':1,'commitment':'a'*64,'path':'c/0/0'};U=(1<<64)-1
def enc(b):return base64.b64encode(b).decode()
def crc(b):
 n=0xffffffff
 for v in b:
  n^=v
  for _ in range(8):n=(n>>1)^(0x82f63b78 if n&1 else 0)
 return n^0xffffffff
def shard(p,x,codec):
 zarr.create_array(str(p),data=x,chunks=(256,32),shards=(1024,32),compressors=[]if codec=='raw'else[zarr.codecs.ZstdCodec(level=3)],fill_value=0.,overwrite=True)
 assert np.asarray(zarr.open_array(str(p),mode='r')[:]).tobytes()==x.tobytes();b=(p/'c/0/0').read_bytes();idx=b[-68:-4];assert crc(idx)==struct.unpack('<I',b[-4:])[0];return b,list(struct.iter_unpack('<QQ',idx))
def size(op):return len((json.dumps(op,separators=(',',':'))+'\n').encode())
results=[]
for codec in ['raw','zstd']:
 for control in ['real','low-entropy']:
  a=t.copy() if control=='real' else np.ones_like(t);replace=ll if control=='real'else np.full_like(t,2)
  with tempfile.TemporaryDirectory()as tmp:
   root=pathlib.Path(tmp);old,oi=shard(root/'base',a,codec)
   for k in range(5):
    x=a.copy();x[:k*256]=replace[:k*256];new,ni=shard(root/f'v{k}',x,codec);sha=hashlib.sha256(new).hexdigest();full=dict(op='compose',path='c/0/0',all=True,sha256=sha,ranges=[dict(data=enc(new))]);ps=[];reuse=0;newlit=0
    for j,(o,n) in enumerate(ni):
     if o==U:continue
     v=new[o:o+n];oo,on=oi[j]
     if oo!=U and on==n and old[oo:oo+on]==v:q=dict(source=0);q=dict(from_=source,offset=oo,length=n);q['from']=q.pop('from_');reuse+=n
     else:q=dict(data=enc(v));newlit+=n
     ps.append((o,n,q))
    ps.sort();at=0;ls=[]
    for o,n,q in ps:
     if o>at:v=new[at:o];ls.append((at,len(v),dict(data=enc(v))));newlit+=len(v)
     ls.append((o,n,q));at=o+n
    if at<len(new):v=new[at:];ls.append((at,len(v),dict(data=enc(v))));newlit+=len(v)
    data=bytearray()
    for o,n,q in ls:
     assert o==len(data);v=old[q['offset']:q['offset']+q['length']]if'from'in q else base64.b64decode(q['data']);assert len(v)==n;data.extend(v)
    assert data==new;delta=dict(op='compose',path='c/0/0',all=True,sha256=sha,ranges=[q for _,_,q in ls]);fs,ds=size(full),size(delta);choice='unchanged'if old==new else('delta'if ds<fs else'full')
    r=dict(codec=codec,control=control,changed=k,whole=len(new),reuse=reuse,new_literals=newlit,full_json=fs,delta_json=ds,choice=choice);results.append(r);print(r,flush=True)
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
