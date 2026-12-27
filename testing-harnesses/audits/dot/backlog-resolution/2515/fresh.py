import pathlib,hashlib,json,struct,blosc2,gzip,shutil,numpy as np
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2b2515');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
go=pathlib.Path('/tmp/zs-base235/zeros3.go');assert sha(go.read_bytes())=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
f=pathlib.Path('/workspace/scratch/59970b1bf780/zs-fashion2350/t10k-images-idx3-ubyte.gz');assert sha(f.read_bytes())=='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073'
plain=gzip.decompress(f.read_bytes());magic,n,h,w=struct.unpack_from('>4I',plain);assert magic==2051 and n==10000
rows=np.frombuffer(plain,dtype=np.uint8,offset=16).reshape(n,h*w)[:4096].tolist()
tokens=[l.split() for l in go.read_text().splitlines()[130000:170000]]
res=[]
for name,values,spec,batch,per,codec in [('fashion-list',rows,blosc2.uint8(),64,4,blosc2.Codec.ZSTD),('go-token-list',tokens,blosc2.string(max_length=max(len(x) for row in tokens for x in row)),512,16,blosc2.Codec.LZ4)]:
 a=d/(name+'.b2');b=d/(name+'-changed.b2');a.unlink(missing_ok=True);b.unlink(missing_ok=True)
 x=blosc2.ListArray(item_spec=spec,storage='batch',batch_rows=batch,items_per_block=per,urlpath=str(a),mode='w',cparams=blosc2.CParams(codec=codec,clevel=3,typesize=1,nthreads=1,use_dict=False,filters=[blosc2.Filter.NOFILTER]*6))
 x.extend(values);x.close();del x;shutil.copyfile(a,b)
 updated=list(values);ix=[45,len(values)//2+3,len(values)-7]
 x=blosc2.open(str(b),mode='a')
 for i in ix:updated[i]=values[i-1];x[i]=updated[i]
 x.close();del x
 def verify(path,want):
  x=blosc2.open(str(path),mode='r');assert len(x)==len(want)
  for i in range(len(want)):
   assert x[i]==want[i],(name,i,type(x[i]))
  z=path.read_bytes();assert z[25]==0xd3
  return dict(path=str(path),sha=sha(z),bytes=len(z),count=len(want),chunks=x.schunk.nchunks,logical=sha(json.dumps(want,separators=(',',':')).encode()))
 aa=verify(a,values);bb=verify(b,updated);res.append(dict(name=name,old=aa,new=bb,edits=ix,batch=batch,per=per,codec=str(codec)))
 print(name,aa['count'],aa['bytes'],bb['bytes'],aa['chunks'],flush=True)
(p/'fresh.json').write_text(json.dumps(res,indent=2)+'\n')
