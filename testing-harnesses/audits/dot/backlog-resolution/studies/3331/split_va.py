import pathlib,sys,json,hashlib,gzip,struct,numpy as np,zstandard as zz,time
p=pathlib.Path(sys.argv[1]);wire=p.read_bytes();assert hashlib.sha256(wire).hexdigest()=='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073';raw=gzip.decompress(wire);assert struct.unpack('>IIII',raw[:16])==(2051,10000,28,28);a=np.frombuffer(raw,dtype='u1',offset=16).reshape(10000,784)
x=a[:4096];queries=a[4096:4128];ids=np.arange(len(x));z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);d=zz.ZstdDecompressor();q32=queries.astype('i4');want=[]
for q in q32:
 dist=np.sum((x.astype('i4')-q)**2,axis=1,dtype='i8');rank=np.lexsort((ids,dist))[:10];want.append([(int(dist[i]),int(i)) for i in rank])
def pack(c,b):
 if b==8:return c.tobytes()
 f=8//b;return np.bitwise_or.reduce(c.reshape(len(c),-1,f).astype('u1')<<np.arange(f,dtype='u1')*b,axis=2).tobytes()
def unpack(w,b,n,width):
 if b==8:return np.frombuffer(w,dtype='u1').reshape(n,width)
 u=np.frombuffer(w,dtype='u1').reshape(n,-1,1);return ((u>> (np.arange(8//b,dtype='u1')*b))&((1<<b)-1)).reshape(n,width)
def pack_res(c,b):
 if b==0:return b''
 if b==4:return pack(c,4)
 return np.packbits(((c[:,:,None]>>np.arange(b,dtype='u1'))&1).reshape(len(c),-1),axis=1,bitorder='little').tobytes()
def unpack_res(b,n,bits):
 if bits==0:return np.zeros((n,784),dtype='u1')
 if bits==4:return unpack(b,4,n,784)
 a=np.unpackbits(np.frombuffer(b,dtype='u1').reshape(n,-1),axis=1,bitorder='little')[:,:784*bits].reshape(n,784,bits)
 return np.sum(a.astype('u1')<<np.arange(bits,dtype='u1'),axis=2,dtype='u1')
models=[];start=time.process_time()
orders={'natural':ids,'source-mean':np.lexsort((ids,np.sum(x,axis=1,dtype='i8')))}
for ordername,order in orders.items():
 ordered=x[order];mapping=order.astype('<u4').tobytes() if ordername!='natural' else b''
 for block in (32,64,128):
  frames=[];base_meta=bytearray();off=0
  for i in range(0,len(x),block):
   b=ordered[i:i+block].tobytes();w=z.compress(b);dg=hashlib.sha256(b).digest();frames.append((w,dg));base_meta+=struct.pack('<4I',i,len(b)//784,off,len(w))+dg;off+=len(w)
  data_cost=off+len(base_meta)+len(mapping)
  for bits in (1,2,4,8):
   # Independent actual serialized index charge: source-order binding + code
   # digest + row count/dim/quantization + compressed code bytes. Physical
   # rowgroup metadata and map already counted in the baseline.
   shift=8-bits;codes=ordered>>shift;codebytes=pack(codes,bits);coded=z.compress(codebytes);meta=struct.pack('<4I',len(x),784,bits,len(coded))+hashlib.sha256(ordered.tobytes()).digest()+hashlib.sha256(codebytes).digest();assert unpack(d.decompress(coded),bits,len(x),784).tobytes()==codes.tobytes();indexcost=len(meta)+len(coded)
   lower=unpack(d.decompress(coded),bits,len(x),784).astype('i4')<<shift;upper=lower+((1<<shift)-1)
   # Store high codes only once. Each group stores just low residual
   # bits with independently verified full reconstructed group digest.
   resframes=[];resbytes=0
   for i in range(0,len(x),block):
    part=ordered[i:i+block];rb=pack_res(part&((1<<shift)-1),shift);w=z.compress(rb) if rb else b'';dg=hashlib.sha256(part.tobytes()).digest()
    rr=unpack_res(d.decompress(w) if w else b'',len(part),shift);recon=(codes[i:i+block]<<shift)|rr
    assert recon.tobytes()==part.tobytes() and hashlib.sha256(recon.tobytes()).digest()==dg
    resframes.append((w,dg));resbytes+=len(w)
   resstored=resbytes+len(base_meta)+len(mapping)+indexcost
   bounds=[];upperbounds=[]
   for q in q32:
    dl=np.maximum(np.maximum(lower-q,q-upper),0);dub=np.maximum(np.abs(q-lower),np.abs(q-upper));bounds.append(np.sum(dl*dl,axis=1,dtype='i8'));upperbounds.append(np.sum(dub*dub,axis=1,dtype='i8'))
   bounds=np.asarray(bounds);upperbounds=np.asarray(upperbounds);groupmins=bounds.reshape(len(queries),-1,block).min(axis=2)
   for nq in (1,8,32):
    thresholds=np.partition(upperbounds[:nq],9,axis=1)[:,9].copy();hits=[[]for _ in range(nq)]
    todo=set(range(len(frames)));reads=0;readbytes=0;full_evals=0;tick=time.process_time()
    while todo:
     # Group ordering seeds promising exact candidates; lower bound is
     # strict for exclusion so equal-distance row identities remain eligible.
     eligible=[g for g in todo if np.any(groupmins[:nq,g]<=thresholds)]
     if not eligible:break
     g=min(eligible,key=lambda g:(int(np.min(groupmins[:nq,g]-thresholds)),g));todo.remove(g)
     w,dg=resframes[g];startrow=g*block;rr=unpack_res(d.decompress(w) if w else b'',block,shift);v=(codes[startrow:startrow+block]<<shift)|rr;assert hashlib.sha256(v.tobytes()).digest()==dg;v=v.astype('i4');readbytes+=len(w);reads+=1
     for j,q in enumerate(q32[:nq]):
      ii=np.flatnonzero(bounds[j,startrow:startrow+block]<=thresholds[j]);full_evals+=len(ii)*784
      dist=np.sum((v[ii]-q)**2,axis=1,dtype='i8');hits[j]=sorted(hits[j]+[(int(ds),int(order[startrow+i]))for ds,i in zip(dist,ii)])[:10]
      if len(hits[j])==10:thresholds[j]=min(thresholds[j],hits[j][-1][0])
    assert hits==want[:nq]
    models.append(dict(order=ordername,block=block,bits=bits,nq=nq,data_bytes=data_cost,index_bytes=indexcost,total_stored=resstored,residual_bytes=resbytes,logical_read=readbytes+len(base_meta)+len(mapping)+indexcost,groups_read=reads,groups_total=len(frames),evaluations=full_evals,full_evaluations=nq*len(x)*784,query_cpu=time.process_time()-tick,exact=True))
print(json.dumps(dict(source_sha=hashlib.sha256(wire).hexdigest(),rows=len(x),dimension=784,queries=len(queries),source='authentic Fashion-MNIST',controls='strict lower bound, independently computed all ranks, actual compressed high-plane and residual bytes; no duplicate full vectors',models=models,total_cpu=time.process_time()-start),indent=2))
