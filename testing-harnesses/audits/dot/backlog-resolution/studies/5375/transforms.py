import pathlib,struct,json,hashlib,time,collections,numpy as np,zstandard as zstd,tarfile,gzip
out=pathlib.Path(__file__).parent/'out'
Z=zstd.ZstdCompressor(level=3);D=zstd.ZstdDecompressor()
def sha(b):return hashlib.sha256(b).hexdigest()
ops=['raw','identity','shuffle','bitplane','xor','xor-shuffle','delta-shuffle','field','field-expdelta','field-mantxor','lag-xor-shuffle','lag-delta-shuffle']
def shuffle(u):return u.astype('<u4',copy=False).view(np.uint8).reshape(-1,4).T.copy().tobytes()
def unshuffle(b,n):return np.frombuffer(b,np.uint8).reshape(4,n).T.copy().view('<u4').reshape(-1)
def residual(u,mode,lag=1):
 r=u.copy()
 if len(r)>lag:
  if mode=='xor':r[lag:]=u[lag:]^u[:-lag]
  else:r[lag:]=u[lag:]-u[:-lag]
 return r
def unrest(r,mode,lag=1):
 if lag==1:
  return np.bitwise_xor.accumulate(r)if mode=='xor'else np.cumsum(r,dtype='<u4')
 u=r.copy()
 for i in range(lag,len(r),lag):
  k=min(lag,len(r)-i)
  if mode=='xor':u[i:i+k]^=u[i-lag:i-lag+k]
  else:u[i:i+k]+=u[i-lag:i-lag+k]
 return u
def field(u,op):
 sign=np.packbits((u>>31).astype(np.uint8),bitorder='little').tobytes();exp=((u>>23)&255).astype(np.uint8)
 mant=(u&0x7fffff).astype('<u4')
 if op=='field-expdelta':exp[1:]=exp[1:]-exp[:-1]
 if op=='field-mantxor':mant[1:]=mant[1:]^mant[:-1]
 return sign+exp.tobytes()+mant.view(np.uint8).reshape(-1,4)[:,:3].T.copy().tobytes()
def unfield(b,n,op):
 signlen=(n+7)//8;sign=np.unpackbits(np.frombuffer(b[:signlen],np.uint8),count=n,bitorder='little').astype('<u4')
 exp=np.frombuffer(b[signlen:signlen+n],np.uint8)
 if op=='field-expdelta':exp=np.cumsum(exp,dtype=np.uint8)
 m=np.zeros((n,4),np.uint8);m[:,:3]=np.frombuffer(b[signlen+n:],np.uint8).reshape(3,n).T;mant=m.view('<u4').reshape(-1)
 if op=='field-mantxor':mant=np.bitwise_xor.accumulate(mant)
 return (sign<<31)|(exp.astype('<u4')<<23)|mant
def transformed(u,op,lag):
 n=len(u)
 if op=='identity':return u.tobytes()
 if op=='shuffle':return shuffle(u)
 if op=='bitplane':
  b=np.unpackbits(u.view(np.uint8).reshape(n,4),axis=1,bitorder='little')
  return np.packbits(b.T,axis=1,bitorder='little').tobytes()
 if op=='xor':return residual(u,'xor').tobytes()
 if op=='xor-shuffle':return shuffle(residual(u,'xor'))
 if op=='delta-shuffle':return shuffle(residual(u,'delta'))
 if op.startswith('field'):return field(u,op)
 if op.startswith('lag-'):return struct.pack('<I',lag)+shuffle(residual(u,'xor'if'xor'in op else'delta',lag))
 raise ValueError(op)
def reverse(b,op,n):
 if op=='identity':return np.frombuffer(b,'<u4')
 if op=='shuffle':return unshuffle(b,n)
 if op=='bitplane':
  width=(n+7)//8;planes=np.unpackbits(np.frombuffer(b,np.uint8).reshape(32,width),axis=1,count=n,bitorder='little')
  return np.packbits(planes.T,axis=1,bitorder='little').copy().view('<u4').reshape(-1)
 if op=='xor':return unrest(np.frombuffer(b,'<u4'),'xor')
 if op=='xor-shuffle':return unrest(unshuffle(b,n),'xor')
 if op=='delta-shuffle':return unrest(unshuffle(b,n),'delta')
 if op.startswith('field'):return unfield(b,n,op)
 if op.startswith('lag-'):lag=struct.unpack('<I',b[:4])[0];return unrest(unshuffle(b[4:],n),'xor'if'xor'in op else'delta',lag)
 raise ValueError(op)
def encode(u,op,lag):
 if op=='raw':return bytes([0])+u.tobytes()
 return bytes([ops.index(op)])+Z.compress(transformed(u,op,lag))
def decode(b,n):
 op=ops[b[0]]
 if op=='raw':return np.frombuffer(b[1:],'<u4')
 return reverse(D.decompress(b[1:]),op,n)
def source_model(path,expected):
 b=path.read_bytes();assert sha(b)==expected
 size=struct.unpack('<Q',b[:8])[0];assert size<=len(b)-8;h=json.loads(b[8:size+8]);data=memoryview(b)[8+size:]
 rec=[]
 for name,x in h.items():
  if name=='__metadata__':continue
  lo,hi=x['data_offsets'];assert 0<=lo<=hi<=len(data)
  if x['dtype']!='F32':continue
  u=np.frombuffer(data[lo:hi],'<u4');assert len(u)==int(np.prod(x['shape']))
  rec.append((name,u,x['shape'][-1]if len(x['shape'])>1 else 1))
 return rec
datasets=[]
for n,s in [('bert-tiny','7fb69ad9f6866d8983183c930e33828f326470bf6ad8bbb2ad4ed957a92e9414'),('minilm','53aa51172d142c89d9012cce15ae4d6cc0ca6895895114379cacb4fab128d9db')]:
 p=pathlib.Path('/tmp/zs-model5375')/(n+'.safetensors');datasets.append((n,source_model(p,s)))
with tarfile.open('/tmp/zs-siftsmall5313.tgz')as z:
 b=z.extractfile('siftsmall_base.fvecs').read();d=struct.unpack('<i',b[:4])[0];u=np.frombuffer(b,'<u4').reshape(-1,d+1)[:,1:].copy().reshape(-1)
datasets.append(('sift',[('base',u,d)]))
b=gzip.open('/tmp/zs-mnist5343/t10k-images-idx3-ubyte.gz','rb').read();_,_,h,w=struct.unpack('>4I',b[:16]);u=np.frombuffer(b[16:],np.uint8).astype('<f4').view('<u4')
datasets.append(('mnist',[('base',u,h*w)]))
records=[]
for family,tensors in datasets:
 for name,u,lag in tensors:
  block=16384;cnt=(len(u)+block-1)//block
  # at most 40 representative blocks per individual tensor; all smaller tensors retained.
  picks=np.unique(np.linspace(0,cnt-1,min(40,cnt),dtype=int))
  for i in picks:
   a=np.ascontiguousarray(u[i*block:(i+1)*block],dtype='<u4')
   if not len(a):continue
   lengths={};times={}
   for op in ops:
    if op.startswith('lag-')and not 1<lag<len(a):continue
    start=time.perf_counter_ns();b=encode(a,op,lag);times[op]=time.perf_counter_ns()-start
    assert decode(b,len(a)).tobytes()==a.tobytes(),(family,name,op,i)
    lengths[op]=len(b)
   bucket='small'if len(a)<1024 else'matrix'if lag>1 else'vector'
   split='train'if int.from_bytes(hashlib.sha256(f'{family}/{name}/{i}'.encode()).digest()[:2],'big')%4==0 else'holdout'
   records.append(dict(family=family,tensor=name,page=int(i),bytes=a.nbytes,lag=lag,bucket=bucket,split=split,sha=sha(a.tobytes()),lengths=lengths,times_ns=times))
 print(family,len(tensors),len([x for x in records if x['family']==family]),'exact',flush=True)
def ranked(train):
 best=collections.Counter();total=collections.Counter()
 for r in train:
  L=r['lengths'];base=min(L['raw'],L['identity']);winner=min(L,key=L.get)
  if winner not in('raw','identity'):best[winner]+=1
  for op,n in L.items():total[op]+=max(0,base-n)
 return [x for x in sorted(total,key=lambda k:(-total[k],-best[k],k))if x not in('raw','identity')]
results=[]
for family in [x[0]for x in datasets]:
 hold=[r for r in records if r['family']==family and r['split']=='holdout']
 local=[r for r in records if r['family']==family and r['split']=='train']
 cross=[r for r in records if r['family']=='bert-tiny'and r['split']=='train']
 for rule,train in [('local',local),('cross-bert',cross)]:
  for n in (1,2,3,4):
   chosen=[];trials=0;timecost=0;total=baseline=oracle=0;regrets=[]
   for r in hold:
    L=r['lengths'];rank=ranked([x for x in train if x['bucket']==r['bucket']]or train);allowed=['raw','identity']+[x for x in rank if x in L][:n]
    b=min(L['raw'],L['identity']);v=min(L[x]for x in allowed);o=min(L.values());total+=v;baseline+=b;oracle+=o;regrets.append(v-o);trials+=len(allowed);timecost+=sum(r['times_ns'][x]for x in allowed);chosen.append(min(allowed,key=L.get))
   results.append(dict(family=family,rule=rule,extra_trials=n,pages=len(hold),sample_raw=sum(r['bytes']for r in hold),baseline=baseline,selected=total,oracle=oracle,max_regret=max(regrets,default=0),trials=trials,encode_ns=timecost,winners=dict(collections.Counter(chosen))))
(out/'search.json').write_text(json.dumps({'pages':records,'selection':results},indent=2)+'\n')
for r in results:
 if r['extra_trials'] in (1,4):print(r['family'],r['rule'],r['extra_trials'],r['pages'],r['baseline'],r['selected'],r['oracle'],r['winners'])
