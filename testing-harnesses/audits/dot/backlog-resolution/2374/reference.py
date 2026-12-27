import hashlib,json,struct,zlib,sys,random,collections,pathlib,os
w=pathlib.Path(sys.argv[1]); p=pathlib.Path(sys.argv[2])
def sha(x):return hashlib.sha256(x).hexdigest()
def c(x):return zlib.compress(x,6)
def dc(x):return zlib.decompress(x)
def vi(v):
 a=bytearray()
 while v>=128:a.append((v&127)|128);v>>=7
 a.append(v);return bytes(a)
def uv(b):
 a=[];v=s=0
 for x in b:
  v|=(x&127)<<s
  if x<128:a.append(v);v=s=0
  else:s+=7
 assert s==0
 return a
def lines(b):
 a=b.split(b'\n')
 return [x+b'\n' for x in a[:-1]]+([a[-1]] if a[-1] else [])
def groups_for(ls,mode):
 for x in ls:
  if mode=='metric':
   if x.startswith((b'# HELP ',b'# TYPE ',b'# UNIT ')):yield x.split(b' ',3)[2]
   elif x.startswith(b'#') or not x.strip():yield b'#other'
   else:yield x.split(b'{',1)[0].split(b' ',1)[0].split(b'\t',1)[0]
  else:
   e=json.loads(x);key=e['key']
   if mode=='directory':g=key.rsplit('/',1)[0] if '/' in key else ''
   elif mode=='extension':g=key.rsplit('.',1)[-1] if '.' in key.rsplit('/',1)[-1] else ''
   elif mode=='operation':g=e['op']
   elif mode=='commit':g=e['commit']
   yield g.encode()
def fmt(xs):return b''.join(vi(len(x))+x for x in xs)
def unfmt(b):
 out=[];i=0
 while i<len(b):
  n=s=0
  while True:
   x=b[i];i+=1;n|=(x&127)<<s;s+=7
   if x<128:break
  out.append(b[i:i+n]);i+=n
 assert i==len(b);return out
def blocks(ls,limit):
 a=[];n=0
 for x in ls:
  if a and n+len(x)>limit:yield a;a=[];n=0
  a.append(x);n+=len(x)
 if a:yield a
def develop(raw,mode,limit):
 ls=lines(raw); labels=list(groups_for(ls,mode)); cats=sorted(set(labels)); cm={x:i for i,x in enumerate(cats)}
 sym=c(fmt(cats)); arr=[];offset=0; sizes=collections.Counter(); proofs=hashlib.sha256()
 for a in blocks(ls,limit):
  ids=[cm[x] for x in labels[offset:offset+len(a)]];offset+=len(a)
  uniq=sorted(set(ids));ix={x:i for i,x in enumerate(uniq)}
  grouped=[[] for _ in uniq]
  for i,x in zip(ids,a):grouped[ix[i]].append(x)
  rawgroups=[b''.join(g) for g in grouped]; gd=[c(g) for g in rawgroups]; pooled=c(b''.join(rawgroups)); seq=c(b''.join(vi(ix[i]) for i in ids))
  presence=c(b''.join(vi(i) for i in uniq))
  splitdir=c(b''.join(vi(len(g)) for g in gd))
  pooldir=c(b''.join(vi(len(g)) for g in rawgroups))
  base=c(b''.join(a)); framehead=24
  sizes.update(dict(baseline=len(base)+len(presence)+framehead,split=len(seq)+len(presence)+len(splitdir)+sum(map(len,gd))+framehead,pooled=len(seq)+len(presence)+len(pooldir)+len(pooled)+framehead,order=len(seq),presence=len(presence),split_directory=len(splitdir),pool_directory=len(pooldir)))
  assert uv(dc(presence))==uniq
  assert uv(dc(splitdir))==list(map(len,gd)); assert uv(dc(pooldir))==list(map(len,rawgroups))
  def reconstruct(gs):
   q=[collections.deque(lines(g)) for g in gs]; r=[q[i].popleft() for i in uv(dc(seq))];assert not any(q);return r
  assert lines(dc(base))==a;assert reconstruct([dc(g) for g in gd])==a
  z=dc(pooled); pos=0; pr=[]
  for n in uv(dc(pooldir)):pr.append(z[pos:pos+n]);pos+=n
  assert pos==len(z);assert reconstruct(pr)==a
  arr.append((a,ids,uniq,gd,seq,presence,splitdir,base,pooled,pooldir))
 for i in ('baseline','split','pooled'):sizes[i]+=len(sym)+16
 assert offset==len(ls);assert sha(b''.join(x for a,*_ in arr for x in a))==sha(raw)
 rng=random.Random(2374); costs=collections.Counter(); count=collections.Counter()
 for width in (8,64):
  for _ in range(128):
   start=rng.randrange(max(1,len(ls)-width+1));end=min(len(ls),start+width);cursor=0;out=[]; pref=f'window{width}'
   cb=cs=cp=len(sym)+16
   for a,ids,uniq,gd,seq,pres,sd,base,pool,pd in arr:
    lo=max(0,start-cursor);hi=min(len(a),end-cursor);cursor+=len(a)
    if lo>=hi:continue
    order=uv(dc(seq)); wanted=set(order[lo:hi]); slots=collections.defaultdict(int);res=[]
    de={i:lines(dc(gd[i])) for i in wanted}
    for j,i in enumerate(order[:hi]):
     if i in wanted:
      if j>=lo:res.append(de[i][slots[i]])
      slots[i]+=1
    assert res==lines(dc(base))[lo:hi];out.extend(res)
    cb+=24+len(pres)+len(base);cs+=24+len(pres)+len(sd)+len(seq)+sum(len(gd[i]) for i in wanted);cp+=24+len(pres)+len(pd)+len(seq)+len(pool)
   assert out==ls[start:end];proofs.update(b''.join(out));count[pref]+=1
   for name,v in zip(('baseline','split','pooled'),(cb,cs,cp)):costs[pref+'_'+name]+=v
 # Both designs can skip blocks by same compressed presence list. Group output is in original global subsequence.
 selected=rng.sample(range(len(cats)),min(64,len(cats)))
 for cat in selected:
  res=[];cb=cs=cp=len(sym)+16
  for a,ids,uniq,gd,seq,pres,sd,base,pool,pd in arr:
   cb+=24+len(pres);cs+=24+len(pres);cp+=24+len(pres)
   if cat not in uniq:continue
   i=uniq.index(cat); got=lines(dc(gd[i]));assert got==[x for x,j in zip(lines(dc(base)),ids) if j==cat];res.extend(got)
   cb+=len(base);cs+=len(sd)+len(gd[i]);cp+=len(pd)+len(pool)
  assert res==[x for x,j in zip(ls,labels) if cm[j]==cat];proofs.update(b''.join(res));count['category']+=1
  for name,v in zip(('baseline','split','pooled'),(cb,cs,cp)):costs['category_'+name]+=v
 return dict(mode=mode,block_limit=limit,source_sha256=sha(raw),records=len(ls),groups=len(cats),blocks=len(arr),label_directory=len(sym),stored=dict(sizes),queries=dict(count),mean_read={k:round(v/count[k.rsplit('_',1)[0]],2) for k,v in costs.items()},query_sha256=proofs.hexdigest())
if __name__=='__main__':
 result=[]
 for label,path,modes in [('django',w/'studies/2329/large-events.jsonl',['directory','extension','operation','commit']),('node',p/'e2e-output.txt',['metric']),('node64k',p/'e2e-64k-page-output.txt',['metric'])]:
  raw=path.read_bytes()
  for mode in modes:
   for lim in (65536,262144,1048576):
    row=develop(raw,mode,lim);row['source']=label;result.append(row)
 print(json.dumps(result,sort_keys=True,indent=2))
