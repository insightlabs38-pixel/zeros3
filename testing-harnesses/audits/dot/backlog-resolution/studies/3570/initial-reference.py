import pathlib,sys,os,struct,hashlib,random,json,time,statistics,math
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar-pack3565';nar=[]
with (d/'object-directory3566.raw').open('rb')as f:
 while b:=f.read(48):
  h,n,off=struct.unpack('<32sQQ',b);nar.append((h,n))
root=base/'zs-dot.xdz0Ui/toolchain/go/src';go=set();bytes_read=0;paths=0
for p in root.rglob('*'):
 if p.is_file():
  n=p.stat().st_size;h=hashlib.file_digest(p.open('rb'),'sha256').digest();go.add((h,n));bytes_read+=n;paths+=1
def p95(a):return sorted(a)[math.ceil(.95*len(a))-1]
def metrics(a):return dict(median=statistics.median(a),p95=p95(a),max=max(a),total=sum(a))
out=[]
for name,keys in [('actual-nar',sorted(nar)),('actual-go-source',sorted(go))]:
 n=len(keys);known=set(keys);rng=random.Random(3570);hits=rng.sample(keys,min(n,2048));missing=[]
 while len(missing)<len(hits):
  k=(hashlib.sha256(rng.randbytes(64)).digest(),rng.randrange(1<<20))
  if k not in known:missing.append(k)
 directory=base/f'zs-prefix-dir3570-{name}.raw'
 with directory.open('wb')as f:
  for i,(h,s)in enumerate(keys):f.write(struct.pack('<32sQQII',h,s,i,0,0))
 rows=[]
 for bits in (0,6,8,10,12,14,16):
  width=2 if n<=65535 else 4;fmt='<H'if width==2 else'<I';table=None
  def prefix(h):return int.from_bytes(h[:2],'big')>>(16-bits)
  if bits:
   counts=[0]*(1<<bits);beg=time.monotonic_ns()
   for h,s in keys:counts[prefix(h)]+=1
   starts=[0]
   for x in counts:starts.append(starts[-1]+x)
   assert starts[-1]==n;table=base/f'zs-prefix-dir3570-{name}-{bits}.raw';table.write_bytes(b''.join(struct.pack(fmt,v)for v in starts));build_ns=time.monotonic_ns()-beg
  else:build_ns=0
  with directory.open('rb')as f:
   p=table.open('rb')if table else None
   def query(k):
    lo,hi=0,n;prefix_bytes=0;record_bytes=0
    if p:
     i=prefix(k[0]);p.seek(i*width);lo,hi=struct.unpack('<HH'if width==2 else'<II',p.read(width*2));prefix_bytes=width*2
    end=hi
    while lo<hi:
     mid=(lo+hi)//2;f.seek(mid*56);a=struct.unpack('<32sQQII',f.read(56));record_bytes+=56
     if a[:2]<k:lo=mid+1
     else:hi=mid
    if lo==end:found=False
    else:f.seek(lo*56);a=struct.unpack('<32sQQII',f.read(56));record_bytes+=56;found=a[:2]==k
    assert found==(k in known)
    return prefix_bytes,record_bytes
   hit=[query(x)for x in hits];miss=[query(x)for x in missing]
   if p:p.close()
  rows.append(dict(bits=bits,offset_width=width,table_bytes=0 if table is None else table.stat().st_size,build_ns=build_ns,hit=metrics([a+b for a,b in hit]),miss=metrics([a+b for a,b in miss]),hit_record_only=metrics([b for a,b in hit]),miss_record_only=metrics([b for a,b in miss])))
 out.append(dict(name=name,records=n,directory=n*56,queries_hit=len(hits),queries_miss=len(missing),rows=rows))
print(json.dumps(dict(go_actual_paths=paths,go_source_bytes=bytes_read,corpora=out),indent=2))
