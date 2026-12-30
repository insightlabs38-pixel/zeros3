import pathlib,sys,json,numpy as np,scipy.io as sio,zstandard as zz,struct,hashlib,collections,random
root=pathlib.Path(sys.argv[1]);manifest=pathlib.Path(sys.argv[2]);z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);dec=zz.ZstdDecompressor();out=[]
def uv(x):
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return b
def rd(b,p):
 v=0;s=0
 while True:
  x=b[p];p+=1;v|=(x&127)<<s
  if x<128:return v,p
  s+=7;assert s<64
def identity(rows,dim,w,entries):
 h=hashlib.sha256(b'ZeroS3 sparse float bits v1\x00'+struct.pack('<QQQ',rows,dim,w))
 for r,c,v in sorted(entries):h.update(struct.pack('<QQQ',r,c,v))
 return h.hexdigest()
def model(entries,n,w,mode,span,scheme,expected):
 # Actual compressed independent frames, complete exact reconstruction.
 groups=collections.defaultdict(list);deps=collections.defaultdict(set);sign=1<<(w*8-1)
 for r,c,v in entries:
  if scheme!='full-row' and r<c:continue
  g=(r//span,c//span) if scheme=='lower-tile' else (r//span,0)
  groups[g].append((r,c,v));deps[r].add(g)
  if scheme!='full-row' and r!=c:deps[c].add(g)
 ids=sorted(groups);gid={g:i for i,g in enumerate(ids)};sizes={};unpacked={}
 for g in ids:
  triples=sorted(groups[g]);coord=bytearray();values=bytearray();by=collections.defaultdict(list)
  for r,c,v in triples:by[r].append((c,v))
  coord+=uv(len(by));prev=-1
  for r,a in sorted(by.items()):
   coord+=uv(r-(g[0]*span-1) if prev<0 else r-prev);prev=r;coord+=uv(len(a));last=(g[1]*span-1 if scheme=='lower-tile' else -1)
   for c,v in a:coord+=uv(c-last);last=c;values+=v.to_bytes(w,'little')
  # Compare exact raw and shuffled value representation, same physical frame
  # admission as sparse archive concept; account for 112B row/tile descriptor.
  def form(sh):
   v=np.frombuffer(values,dtype='u1').reshape(-1,w).T.copy().tobytes() if sh else bytes(values)
   return bytes([sh])+struct.pack('<I',len(coord))+coord+v
  candidate=[(z.compress(form(sh)),sh)for sh in (0,1)];wire,sh=min(candidate,key=lambda q:len(q[0]));raw=dec.decompress(wire);assert raw==form(sh);cn=struct.unpack_from('<I',raw,1)[0];p=raw[5:5+cn];val=raw[5+cn:];val=np.frombuffer(val,dtype='u1').reshape(w,-1).T.copy().tobytes() if sh else val
  k=0;nr,k=rd(p,k);rec=[];r=g[0]*span-1;vi=0
  for _ in range(nr):
   d,k=rd(p,k);r+=d;nn,k=rd(p,k);c=g[1]*span-1 if scheme=='lower-tile' else -1
   for j in range(nn):
    d,k=rd(p,k);c+=d;v=int.from_bytes(val[vi:vi+w],'little');vi+=w;rec.append((r,c,v))
  assert rec==triples and k==len(p) and vi==len(val);sizes[g]=len(wire);unpacked[g]=rec
 reconstructed=[]
 for g in ids:
  for r,c,v in unpacked[g]:
   reconstructed.append((r,c,v))
   if scheme!='full-row' and r!=c:reconstructed.append((c,r,v^(sign if mode=='skew-symmetric' else 0)))
 assert identity(n,n,w,reconstructed)==expected
 # Explicit exact per-row group membership; no dense bitmap. Full-row group
 # address is implicit and needs no additional directory.
 ix=bytearray()
 if scheme!='full-row':
  last=-1
  for row,gs in sorted(deps.items()):
   ix+=uv(row-last);last=row;ix+=uv(len(gs));prev=-1
   for g in sorted(gs):i=gid[g];ix+=uv(i-prev);prev=i
  idx=z.compress(ix);decoded=dec.decompress(idx);assert decoded==ix;at=0;row=-1;recon={}
  while at<len(decoded):
   d,at=rd(decoded,at);row+=d;nGroup,at=rd(decoded,at);prev=-1;gs=set()
   for j in range(nGroup):d,at=rd(decoded,at);prev+=d;gs.add(ids[prev])
   recon[row]=gs
  assert recon==dict(deps);indexBytes=len(idx)+64
 else:indexBytes=0
 maskBytes=0;maskDeps=collections.defaultdict(set)
 if scheme=='lower-tile':
  for g in ids:
   rowMask=0;colMask=0
   for r,c,v in unpacked[g]:rowMask|=1<<(r%span);colMask|=1<<(c%span)
   wmask=(span+7)//8;maskBytes+=2*wmask
   p=rowMask.to_bytes(wmask,'little')+colMask.to_bytes(wmask,'little');rm=int.from_bytes(p[:wmask],'little');cm=int.from_bytes(p[wmask:],'little')
   for i in range(span):
    if rm&(1<<i):maskDeps[g[0]*span+i].add(g)
    if cm&(1<<i):maskDeps[g[1]*span+i].add(g)
  assert dict(maskDeps)==dict(deps)
 meta=176+112*len(ids)+indexBytes
 rng=random.Random(31337);q=[rng.randrange(n)for _ in range(32)];exactRows=collections.defaultdict(list)
 for r,c,v in entries:exactRows[r].append((c,v))
 for row in q:
  rec=[]
  for g in deps[row]:
   for r,c,v in unpacked[g]:
    if r==row:rec.append((c,v))
    if scheme!='full-row' and c==row and r!=row:rec.append((r,v^(sign if mode=='skew-symmetric' else 0)))
  assert sorted(rec)==sorted(exactRows[row])
 return dict(scheme=scheme,span=span,frames=len(ids),index=indexBytes,stored=meta+sum(sizes.values()),directory=meta,maskBytes=maskBytes,maskStored=meta-indexBytes+maskBytes+sum(sizes.values()),meanSingleWarm=sum(sum(sizes[g]for g in deps[r])for r in q)/len(q),meanSingleCold=meta+sum(sum(sizes[g]for g in deps[r])for r in q)/len(q),batch32Warm=sum(sizes[g]for g in set().union(*(deps[r]for r in q))),batch32Cold=meta+sum(sizes[g]for g in set().union(*(deps[r]for r in q))))
for a in json.load(open(manifest)):
 m=sio.mmread(root/a['file']).tocoo();w=a['width'];v=m.data.astype('<f'+str(w)).view('<u'+str(w));entries=sorted((int(r),int(c),int(z))for r,c,z in zip(m.row,m.col,v));assert identity(a['rows'],a['dim'],w,entries)==a['sourceSHA']
 cases=[model(entries,a['rows'],w,a['mode'],span,scheme,a['sourceSHA'])for span in (16,32,64,128)for scheme in ('lower-tile',)]
 out.append(dict(name=a['name'],storedEntries=a['stored'],expanded=a['expanded'],cases=cases))
print(json.dumps(out,separators=(',',':')))
