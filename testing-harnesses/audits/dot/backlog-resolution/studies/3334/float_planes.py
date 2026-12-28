import pathlib,sys,io,zipfile,json,hashlib,struct,time,numpy as np,zstandard as zz
archive=pathlib.Path(sys.argv[1]).read_bytes();assert hashlib.sha256(archive).hexdigest()=='c00b803081a5c797cd5e4b83700a9810b38d53d9d84e01917e090e1fdbc81031';z0=zipfile.ZipFile(io.BytesIO(archive));z0=zipfile.ZipFile(io.BytesIO(z0.read('UCI HAR Dataset.zip')))
allx=np.loadtxt(io.BytesIO(z0.read('UCI HAR Dataset/train/X_train.txt')));allq=np.loadtxt(io.BytesIO(z0.read('UCI HAR Dataset/test/X_test.txt')))
oracle=json.load(open('studies/3332/out/result.json'));z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);d=zz.ZstdDecompressor();results=[]
def pack(c,b):
 if b==0:return b''
 if b%8==0:
  # Exact low bytes in little endian, strip unused bytes.
  return c.view('u1').reshape(len(c),c.shape[1],c.itemsize)[:,:,:b//8].copy().tobytes()
 return np.packbits(((c[:,:,None]>>np.arange(b,dtype=c.dtype))&1).astype('u1').reshape(len(c),-1),axis=1,bitorder='little').tobytes()
def unpack(w,n,dim,b,dt):
 dt=np.dtype(dt)
 if b==0:return np.zeros((n,dim),dtype=dt)
 if b%8==0:
  a=np.zeros((n,dim,dt.itemsize),dtype='u1');a[:,:,:b//8]=np.frombuffer(w,dtype='u1').reshape(n,dim,b//8);return a.view(dt).reshape(n,dim)
 a=np.unpackbits(np.frombuffer(w,dtype='u1').reshape(n,-1),axis=1,bitorder='little')[:,:dim*b].reshape(n,dim,b).astype(dt)
 return np.sum(a<<np.arange(b,dtype=dt),axis=2,dtype=dt)
for om in oracle['receipts']:
 mode=om['mode'];size=4 if mode=='f32' else 8;width=size*8;dt=np.dtype('<u'+str(size));ft=np.dtype('<f'+str(size));sign=np.array(1<<(width-1),dtype=dt);maxu=np.array((1<<width)-1,dtype=dt)
 x=allx[oracle['source_rows']].astype(ft);queries=allq[oracle['heldout_rows']].astype(ft);n,dim=x.shape;assert np.isfinite(x).all() and np.isfinite(queries).all();assert np.max(np.abs(x))<=1 and np.max(np.abs(queries))<=1
 def ordered(v):return np.where(v&sign,~v,v^sign).astype(dt)
 def invert(v):return np.where(v&sign,v^sign,~v).astype(dt)
 u=ordered(x.view(dt));low_domain=ordered(np.array([-1],dtype=ft).view(dt))[0];hi_domain=ordered(np.array([1],dtype=ft).view(dt))[0];scale=om['binary_exponent']//2
 frac=23 if size==4 else 52;eb=8 if size==4 else 11;bias=127 if size==4 else 1023;fmask=(1<<frac)-1;emask=(1<<eb)-1
 def lattice(v):
  v=int(v);e=(v>>frac)&emask;m=v&fmask
  if e==0:ex=1-bias-frac
  else:ex=e-bias-frac;m|=1<<frac
  if m==0:return 0
  if ex>=scale:m<<=ex-scale
  else:assert m%(1<<(scale-ex))==0;m>>=scale-ex
  return -m if v>>(width-1) else m
 ql=[[lattice(b)for b in a]for a in queries.view(dt)];qfloor=np.floor(queries.astype('f8')*(1<<24)).astype('i8');expected=[[(int(h['mantissa']),h['row'])for h in q['top']]for q in om['queries']]
 block=64;metadata_size=0;baseline=0;frames0=[]
 for i in range(0,n,block):
  b=x[i:i+block].tobytes();w=z.compress(b);baseline+=len(w);metadata_size+=48;frames0.append(hashlib.sha256(b).digest())
 baseline+=metadata_size
 for bits in (4,8,12,16):
  shift=width-bits;tick=time.process_time();h=u>>shift;p=pack(h,bits);enc=z.compress(p);hc=unpack(d.decompress(enc),n,dim,bits,dt);assert np.array_equal(hc,h);index_bytes=len(enc)+88;res=[];resbytes=0
  mask=np.array((1<<shift)-1,dtype=dt)
  for i in range(0,n,block):
   l=u[i:i+block]&mask;w=z.compress(pack(l,shift));res.append(w);resbytes+=len(w)
   recon=invert((hc[i:i+block]<<shift)|unpack(d.decompress(w),block,dim,shift,dt));assert hashlib.sha256(recon.tobytes()).digest()==frames0[i//block]
  lo=np.maximum(hc<<shift,low_domain);hi=np.minimum((hc<<shift)|mask,hi_domain)
  lo=np.floor(invert(lo).view(ft).astype('f8')*(1<<24)).astype('i8');hi=np.floor(invert(hi).view(ft).astype('f8')*(1<<24)).astype('i8');assert np.all(lo<=hi)
  lows=[];ups=[]
  for q in qfloor:
   # Exact integer interval lower/upper bounds at 2^-24 grid.
   dl=np.maximum(np.maximum(lo-q-1,q-hi-1),0);du=np.maximum(np.abs(lo-q),np.abs(hi-q))+2
   lows.append(np.sum(dl*dl,axis=1,dtype='i8'));ups.append(np.sum(du*du,axis=1,dtype='i8'))
  lows=np.asarray(lows);ups=np.asarray(ups);groupmin=lows.reshape(len(queries),-1,block).min(axis=2);build_cpu=time.process_time()-tick
  # Exact distances use true raw floats at 2^scale; upper-bound grid integer
  # conversion rounds toward +infinity, never excludes an exact tie.
  sc=-(om['binary_exponent']+48)
  assert sc>=0
  def ceilgrid(v):return (v+(1<<sc)-1)>>sc if sc else v
  for nq in (1,4,16):
   tick=time.process_time();theta=np.partition(ups[:nq],9,axis=1)[:,9].copy();hits=[[]for _ in range(nq)];remaining=set(range(len(res)));read=0;groups=0;evals=0
   while remaining:
    eligible=[g for g in remaining if np.any(groupmin[:nq,g]<=theta)]
    if not eligible:break
    g=min(eligible,key=lambda g:(int(np.min(groupmin[:nq,g]-theta)),g));remaining.remove(g);i=g*block
    # Read only decoded high index plus selected residual bytes.
    v=invert((hc[i:i+block]<<shift)|unpack(d.decompress(res[g]),block,dim,shift,dt));assert hashlib.sha256(v.tobytes()).digest()==frames0[g];read+=len(res[g]);groups+=1
    exactrows={}
    for j in range(nq):
     ii=np.flatnonzero(lows[j,i:i+block]<=theta[j]);scores=[]
     for k in ii:
      k=int(k)
      if k not in exactrows:exactrows[k]=[lattice(b)for b in v[k]]
      val=sum((a-b)**2 for a,b in zip(exactrows[k],ql[j]));scores.append((val,i+k));evals+=dim
     hits[j]=sorted(hits[j]+scores)[:10]
     if len(hits[j])==10:theta[j]=min(theta[j],ceilgrid(hits[j][-1][0]))
   assert hits==expected[:nq],(mode,bits,nq)
   results.append(dict(mode=mode,bits=bits,nq=nq,baseline=baseline,total_stored=index_bytes+resbytes+metadata_size,index_bytes=index_bytes,residual_bytes=resbytes,logical_read=index_bytes+read+metadata_size,groups_read=groups,groups_total=len(res),exact_evals=evals,full_evals=nq*n*dim,build_and_full_bounds_cpu=build_cpu,selection_cpu=time.process_time()-tick,exact=True))
print(json.dumps(dict(source_sha=oracle['archive_sha'],corpus='UCI HAR genuine f32/f64 scientific features',rows=n,dimension=dim,results=results),indent=2))
