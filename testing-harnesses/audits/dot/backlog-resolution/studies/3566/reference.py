import pathlib,sys,os,struct,json,hashlib,base64,subprocess,random,math,statistics
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar-pack3565';pack=d/'first-path.raw';manifest=json.load(open(d/'manifest.json'));prior=json.load(open(pathlib.Path(__file__).parent.parent/'3565/out/result.json'))
def sha(b):return hashlib.sha256(b).digest()
def comp(b):return subprocess.check_output(['zstd','-q','-3','--check','--stream-size='+str(len(b)),'-c'],input=b)
raw_size=pack.stat().st_size;directory=[]
with pack.open('rb')as f:
 while f.tell()<raw_size:
  h=f.read(32);n=struct.unpack('<Q',f.read(8))[0];off=f.tell();assert n<=raw_size-off;directory.append((h,n,off));f.seek(n,1)
assert len(directory)==prior['unique_files'];directory.sort();dirfile=d/'object-directory3566.raw';dirfile.write_bytes(b''.join(struct.pack('<32sQQ',*r)for r in directory))
host={}
for tag,rows in manifest.items():
 root=base/'zs-erofs3448'/('source'if tag=='original'else'hybrid3495-holdout')
 for r in rows:
  if r['kind']=='f':host.setdefault((bytes.fromhex(r['h']),r['n']),root/os.fsdecode(base64.b64decode(r['path'])))
assert set(host)=={(h,n)for h,n,_ in directory};rng=random.Random(3566);queries=[]
eligible=[(h,n)for h,n,_ in directory if n>0]
for h,n in rng.sample(eligible,min(96,len(eligible))):
 k=min(4096,n);off=rng.randrange(n-k+1);queries.append((h,n,off,k))
for h,n in sorted(eligible,key=lambda x:x[1],reverse=True)[:5]:
 for off in sorted(set([0,max(0,n//2-13),max(0,n-4096)])):
  queries.append((h,n,off,min(4096,n-off)))
def read_obj(f,h,n):
 lo,hi=0,len(directory);reads=0
 while lo<hi:
  mid=(lo+hi)//2;f.seek(mid*48);r=struct.unpack('<32sQQ',f.read(48));reads+=48
  if r[:2]<(h,n):lo=mid+1
  else:hi=mid
 f.seek(lo*48);a,b,off=struct.unpack('<32sQQ',f.read(48));reads+=48;assert(a,b)==(h,n);return off,reads
rows=[]
for step in (256<<10,1<<20,4<<20):
 prefix=d/f'framed-{step}';idx=prefix.with_suffix('.idx');body=prefix.with_suffix('.zst');records=[]
 with pack.open('rb')as f,body.open('wb')as o:
  while b:=f.read(step):
   c=comp(b);records.append((o.tell(),len(c),len(b),sha(b),sha(c)));o.write(c)
 with idx.open('wb')as f:
  f.write(struct.pack('<8sQQ',b'NARF3566',step,raw_size));f.write(b''.join(struct.pack('<QII32s32s',*r)for r in records))
 metrics=[]
 with body.open('rb')as f,idx.open('rb')as ix,dirfile.open('rb')as dr:
  for h,n,off,count in queries:
   start,dirreads=read_obj(dr,h,n);at=start+off;remaining=count;parts=[];wire=decoded=ireads=0
   while remaining:
    i=at//step;ix.seek(24+80*i);compOff,compLen,rawLen,plainHash,wireHash=struct.unpack('<QII32s32s',ix.read(80));ireads+=80
    f.seek(compOff);z=f.read(compLen);assert len(z)==compLen and sha(z)==wireHash;p=subprocess.check_output(['zstd','-dc'],input=z);assert len(p)==rawLen and sha(p)==plainHash
    wire+=compLen;decoded+=rawLen;within=at%step;k=min(remaining,rawLen-within);assert k>0;parts.append(p[within:within+k]);remaining-=k;at+=k
   actual=b''.join(parts)
   with host[(h,n)].open('rb')as g:g.seek(off);expected=g.read(count)
   assert actual==expected;metrics.append(dict(returned=count,wire=wire,decoded=decoded,directory=dirreads,index=ireads))
 def p95(a):return sorted(a)[math.ceil(.95*len(a))-1]
 frac=[x['decoded']/x['returned']for x in metrics];wireFrac=[(x['wire']+x['directory']+x['index'])/x['returned']for x in metrics]
 total=body.stat().st_size+idx.stat().st_size+dirfile.stat().st_size+prior['metadata_compressed']['zstd']['bytes']
 rows.append(dict(frame=step,frames=len(records),body=body.stat().st_size,index=idx.stat().st_size,directory=dirfile.stat().st_size,manifest=prior['metadata_compressed']['zstd']['bytes'],total=total,query_count=len(metrics),returned=sum(x['returned']for x in metrics),wire=sum(x['wire']for x in metrics),decoded=sum(x['decoded']for x in metrics),directory_read=sum(x['directory']for x in metrics),index_read=sum(x['index']for x in metrics),decode_overfetch_median=statistics.median(frac),decode_overfetch_p95=p95(frac),wire_plus_index_overfetch_median=statistics.median(wireFrac),wire_plus_index_overfetch_p95=p95(wireFrac)))
print(json.dumps(dict(query_semantics='known payload digest and length; tree path manifest not read per query, but fully priced in storage totals',rows=rows),indent=2))
