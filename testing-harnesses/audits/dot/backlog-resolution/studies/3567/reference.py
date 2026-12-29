import pathlib,sys,os,struct,json,hashlib,base64,subprocess,random,math,statistics
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar-pack3565';pack=d/'first-path.raw';manifest=json.load(open(d/'manifest.json'));prior=json.load(open(pathlib.Path(__file__).parent.parent/'3565/out/result.json'));baseline=json.load(open(pathlib.Path(__file__).parent.parent/'3543/out/result.json'))['rows'];expected={r['name']:(r['wire'],r['wire_sha'])for r in baseline}
sha=lambda b:hashlib.sha256(b).digest()
def comp(b):return subprocess.check_output(['zstd','-q','-3','--check','--stream-size='+str(len(b)),'-c'],input=b)
def decomp(b):return subprocess.check_output(['zstd','-dc'],input=b)
def token(s):
 if isinstance(s,str):s=s.encode()
 return struct.pack('<Q',len(s))+s+bytes((-len(s))%8)
raw_size=pack.stat().st_size;directory=[]
with pack.open('rb')as f:
 while f.tell()<raw_size:
  h=f.read(32);n=struct.unpack('<Q',f.read(8))[0];off=f.tell();assert n<=raw_size-off;directory.append((h,n,off));f.seek(n,1)
directory.sort();host={}
for tag,rows in manifest.items():
 root=base/'zs-erofs3448'/('source'if tag=='original'else'hybrid3495-holdout')
 for r in rows:
  if r['kind']=='f':host.setdefault((bytes.fromhex(r['h']),r['n']),root/os.fsdecode(base64.b64decode(r['path'])))
assert set(host)=={(h,n)for h,n,_ in directory};rng=random.Random(3566);queries=[];eligible=[(h,n)for h,n,_ in directory if n>0]
for h,n in rng.sample(eligible,min(96,len(eligible))):
 k=min(4096,n);queries.append((h,n,rng.randrange(n-k+1),k))
for h,n in sorted(eligible,key=lambda x:x[1],reverse=True)[:5]:
 for off in sorted(set([0,max(0,n//2-13),max(0,n-4096)])):queries.append((h,n,off,min(4096,n-off)))
def p95(a):return sorted(a)[math.ceil(.95*len(a))-1]
rows=[]
for threshold,step in [(64,16<<10),(64,64<<10),(64,256<<10),(4096,64<<10)]:
 prefix=d/f'hybrid-{threshold}-{step}'
 paths={k:prefix.with_suffix('.'+k)for k in ('dir','inline','map','idx','data')};chunks={};zero_chunks=0;reused=0;inline_files=0;records=[];maps=[]
 with pack.open('rb')as inp,paths['inline'].open('wb')as inline,paths['data'].open('w+b')as body:
  for h,n,off in directory:
   inp.seek(off)
   if n<=threshold:
    at=inline.tell();b=inp.read(n);assert len(b)==n and sha(b)==h;inline.write(b);records.append((h,n,at,0,0));inline_files+=1;continue
   at=len(maps);remaining=n
   while remaining:
    b=inp.read(min(step,remaining));assert b;remaining-=len(b)
    if not any(b):maps.append(0);zero_chunks+=1;continue
    k=(sha(b),len(b));old=chunks.get(k)
    if old:
     idx,co,cl=old;cur=body.tell();body.seek(co);assert decomp(body.read(cl))==b;body.seek(cur);maps.append(idx);reused+=1;continue
    c=comp(b);co=body.tell();body.write(c);idx=len(chunks)+1;chunks[k]=(idx,co,len(c));maps.append(idx)
   records.append((h,n,at,len(maps)-at,1))
 with paths['dir'].open('wb')as f:
  for r in records:f.write(struct.pack('<32sQQII',*r))
 with paths['map'].open('wb')as f:
  for i in maps:f.write(struct.pack('<I',i))
 with paths['idx'].open('wb')as ix,paths['data'].open('rb')as body:
  for (rawhash,rawlen),(i,off,n) in sorted(chunks.items(),key=lambda x:x[1][0]):
   body.seek(off);c=body.read(n);ix.write(struct.pack('<QII32s32s',off,n,rawlen,rawhash,sha(c)))
 with paths['dir'].open('rb')as dr,paths['inline'].open('rb')as il,paths['map'].open('rb')as mp,paths['idx'].open('rb')as ix,paths['data'].open('rb')as body:
  def find(h,n,metrics):
   lo,hi=0,len(records)
   while lo<hi:
    mid=(lo+hi)//2;dr.seek(mid*56);a=struct.unpack('<32sQQII',dr.read(56));metrics['dir']+=56
    if a[:2]<(h,n):lo=mid+1
    else:hi=mid
   dr.seek(lo*56);a=struct.unpack('<32sQQII',dr.read(56));metrics['dir']+=56;assert a[:2]==(h,n);return a
  def selected(r,off,count,metrics):
   h,n,ptr,cn,kind=r;assert 0<=off<=n and count<=n-off
   if kind==0:
    il.seek(ptr+off);b=il.read(count);assert len(b)==count;metrics['wire']+=count;return b
   out=[]
   while count:
    i=off//step;assert i<cn;mp.seek(4*(ptr+i));j=struct.unpack('<I',mp.read(4))[0];metrics['map']+=4;within=off%step;k=min(count,step-within,n-off)
    if j==0:out.append(bytes(k))
    else:
     ix.seek((j-1)*80);co,cl,rl,rh,wh=struct.unpack('<QII32s32s',ix.read(80));metrics['idx']+=80;body.seek(co);z=body.read(cl);assert sha(z)==wh;q=decomp(z);assert len(q)==rl and sha(q)==rh and within+k<=rl;out.append(q[within:within+k]);metrics['wire']+=cl;metrics['decoded']+=rl
    off+=k;count-=k
   return b''.join(out)
  def metric():return dict(dir=0,map=0,idx=0,wire=0,decoded=0)
  # Independent complete native-like payload identity, not only samples.
  for h,n,_,_,_ in records:
   m=metric();r=find(h,n,m);z=hashlib.sha256()
   for at in range(0,n,step):z.update(selected(r,at,min(step,n-at),m))
   assert z.digest()==h
  def reconstruct(rs):
   h=hashlib.sha256();size=0;stack=[]
   def emit(b):
    nonlocal size
    h.update(b);size+=len(b)
   def tok(x):emit(token(x))
   tok('nix-archive-1')
   for x in rs:
    name=os.fsdecode(base64.b64decode(x['path']));parent,_,child=name.rpartition('/')
    if name:
     while stack and stack[-1]!=parent:
      z=stack.pop();tok(')')
      if z:tok(')')
     assert stack and stack[-1]==parent
     for t in ('entry','(','name',os.fsencode(child),'node'):tok(t)
    tok('(');tok('type')
    if x['kind']=='d':tok('directory');stack.append(name);continue
    if x['kind']=='s':tok('symlink');tok('target');tok(base64.b64decode(x['target']))
    else:
     tok('regular')
     if x['x']:tok('executable');tok('')
     tok('contents');n=x['n'];emit(struct.pack('<Q',n));m=metric();r=find(bytes.fromhex(x['h']),n,m)
     for at in range(0,n,step):emit(selected(r,at,min(step,n-at),m))
     emit(bytes((-n)%8))
    tok(')')
    if name:tok(')')
   while stack:
    z=stack.pop();tok(')')
    if z:tok(')')
   return size,h.hexdigest()
  proof={k:reconstruct(v)for k,v in manifest.items()};assert all(v==expected[k]for k,v in proof.items())
  metrics=[]
  for h,n,off,k in queries:
   m=metric();r=find(h,n,m);actual=selected(r,off,k,m)
   with host[(h,n)].open('rb')as f:f.seek(off);assert actual==f.read(k)
   m['returned']=k;metrics.append(m)
 sizes={k:p.stat().st_size for k,p in paths.items()};sizes['manifest']=prior['metadata_compressed']['zstd']['bytes'];total=sum(sizes.values());a=[x['decoded']/x['returned']for x in metrics];w=[(x['wire']+x['dir']+x['idx']+x['map'])/x['returned']for x in metrics]
 rows.append(dict(threshold=threshold,chunk=step,inline_files=inline_files,zero_chunks=zero_chunks,reused_chunks=reused,unique_nonzero_chunks=len(chunks),sizes=sizes,total=total,whole_nar_proof=proof,query_count=len(metrics),returned=sum(x['returned']for x in metrics),wire=sum(x['wire']for x in metrics),decoded=sum(x['decoded']for x in metrics),directory_read=sum(x['dir']for x in metrics),map_read=sum(x['map']for x in metrics),index_read=sum(x['idx']for x in metrics),decoded_median=statistics.median(a),decoded_p95=p95(a),wire_plus_index_median=statistics.median(w),wire_plus_index_p95=p95(w)))
print(json.dumps(dict(query_semantics='known object digest and length; path manifest fully priced but not reread',rows=rows),indent=2))
