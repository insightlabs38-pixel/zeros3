import os,pathlib,sys,struct,json,hashlib,base64,subprocess,random,math,statistics
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar-pack3565';manifest=json.load(open(d/'manifest.json'));prior=json.load(open(pathlib.Path(__file__).parent.parent/'3567/out/result.json'))
host={}
for tag,rows in manifest.items():
 root=base/'zs-erofs3448'/('source'if tag=='original'else'hybrid3495-holdout')
 for r in rows:
  if r['kind']=='f':host.setdefault((bytes.fromhex(r['h']),r['n']),root/os.fsdecode(base64.b64decode(r['path'])))
eligible=sorted(k for k in host if k[1]>0);rng=random.Random(3566);queries=[]
for h,n in rng.sample(eligible,min(96,len(eligible))):
 k=min(4096,n);queries.append((h,n,rng.randrange(n-k+1),k))
for h,n in sorted(eligible,key=lambda x:x[1],reverse=True)[:5]:
 for off in sorted(set([0,max(0,n//2-13),max(0,n-4096)])):queries.append((h,n,off,min(4096,n-off)))
sha=lambda b:hashlib.sha256(b).digest()
def p95(a):return sorted(a)[math.ceil(.95*len(a))-1]
rows=[]
for x in prior['rows']:
 step=x['chunk'];threshold=x['threshold'];p=d/f'hybrid-{threshold}-{step}';paths={k:p.with_suffix('.'+k)for k in ('dir','inline','map','idx','data')};n=paths['dir'].stat().st_size//56
 keys=[]
 with paths['dir'].open('rb')as f:
  for i in range(n):a=struct.unpack('<32sQQII',f.read(56));keys.append(a[:2])
 assert keys==sorted(host)
 for bits in (0,8,10,12):
  width=2;table=None;starts=None
  def prefix(h):return int.from_bytes(h[:2],'big')>>(16-bits)
  if bits:
   path=base/f'zs-prefix-dir3570-actual-nar-{bits}.raw';raw=path.read_bytes();starts=struct.unpack('<'+'H'*((1<<bits)+1),raw);assert starts[-1]==n
   for i,k in enumerate(keys):q=prefix(k[0]);assert starts[q]<=i<starts[q+1]
   table=path.open('rb')
  metrics=[]
  with paths['dir'].open('rb')as dr,paths['inline'].open('rb')as il,paths['map'].open('rb')as mp,paths['idx'].open('rb')as ix,paths['data'].open('rb')as body:
   for h,s,off,count in queries:
    if table:
     q=prefix(h);table.seek(2*q);lo,hi=struct.unpack('<HH',table.read(4));pref=4
    else:lo,hi,pref=0,n,0
    rd=0;found=None
    while lo<hi:
     mid=(lo+hi)//2;dr.seek(mid*56);r=struct.unpack('<32sQQII',dr.read(56));rd+=56
     if r[:2]==(h,s):found=r;break
     if r[:2]<(h,s):lo=mid+1
     else:hi=mid
    assert found;_,_,ptr,cn,kind=found;wire=decoded=mread=iread=0
    if kind==0:il.seek(ptr+off);actual=il.read(count);wire=count
    else:
     at=off;remain=count;parts=[]
     while remain:
      i=at//step;assert i<cn;mp.seek(4*(ptr+i));j=struct.unpack('<I',mp.read(4))[0];mread+=4;within=at%step;k=min(remain,step-within,s-at)
      if j==0:parts.append(bytes(k))
      else:
       ix.seek((j-1)*80);co,cl,rl,rh,wh=struct.unpack('<QII32s32s',ix.read(80));iread+=80;body.seek(co);z=body.read(cl);assert sha(z)==wh;q=subprocess.check_output(['zstd','-dc'],input=z);assert len(q)==rl and sha(q)==rh;parts.append(q[within:within+k]);wire+=cl;decoded+=rl
      at+=k;remain-=k
     actual=b''.join(parts)
    with host[(h,s)].open('rb')as f:f.seek(off);assert actual==f.read(count)
    total=pref+rd+wire+mread+iread;metrics.append(dict(returned=count,prefix=pref,directory=rd,wire=wire,map=mread,index=iread,decoded=decoded,total=total,ratio=total/count))
  if table:table.close()
  ratios=[m['ratio']for m in metrics];extra=0 if not bits else ((1<<bits)+1)*2
  rows.append(dict(threshold=threshold,chunk=step,bits=bits,table=extra,total_storage=x['total']+extra,query_count=len(metrics),returned=sum(m['returned']for m in metrics),total_read=sum(m['total']for m in metrics),body_wire=sum(m['wire']for m in metrics),directory=sum(m['directory']for m in metrics),prefix=sum(m['prefix']for m in metrics),median=statistics.median(ratios),p95=p95(ratios),max=max(ratios)))
print(json.dumps(dict(query_semantics='known object digest and size, explicit prefix/dir/chunk-index/body reads; full tree manifests priced but not per-path reads',rows=rows),indent=2))
