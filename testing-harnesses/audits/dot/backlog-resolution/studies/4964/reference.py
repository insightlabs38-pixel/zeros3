"""Research-only independent canonical ZRN1 tree model from DF239 source.
No native or physical storage claim. Inline-only true Go-source lines.
"""
import pathlib,sys,struct,hashlib,json,collections
H=lambda b:hashlib.sha256(b).digest()
MASK=(1<<64)-1
def u(n):
 b=bytearray()
 while n>=128:b.append((n&127)|128);n>>=7
 b.append(n);return bytes(b)
def du(b,i):
 x=0;start=i
 for sh in range(0,70,7):
  c=b[i];i+=1;x|=(c&127)<<sh
  if c<128:
   assert u(x)==b[start:i]
   return x,i
 raise ValueError("varint")
def ends(k,w,level):
 h=(14695981039346656037+level)&MASK
 for c in k:h=((h^c)*1099511628211)&MASK
 h^=h>>32;h=(h*0xd6e8feb86659fd93)&MASK;h^=h>>32
 return h>>32 < (w<<32)//3072
def encode(level,es):
 b=bytearray(b'ZRN1'+bytes((level,0,0,0))+struct.pack('<I',len(es)));prev=b''
 for k,v in es:
  n=0
  while n<min(len(prev),len(k)) and prev[n]==k[n]:n+=1
  b+=u(n)+u(len(k)-n)+k[n:]
  if level: b+=v[0]+u(v[1])
  else:b+=u(len(v)+1)+v
  prev=k
 return bytes(b)
def parse(b):
 assert b[:4]==b'ZRN1' and b[5:8]==bytes(3)
 level=b[4];n=struct.unpack_from('<I',b,8)[0];i=12;prev=b'';es=[]
 for _ in range(n):
  p,i=du(b,i);s,i=du(b,i);assert p<=len(prev) and i+s<=len(b)
  k=prev[:p]+b[i:i+s];i+=s
  assert not es or prev<k
  if level:
   h=b[i:i+32];i+=32;z,i=du(b,i);v=h,z
  else:
   z,i=du(b,i);assert z>0 and i+z-1<=len(b);v=b[i:i+z-1];i+=z-1;assert v[:1]==b'\x00'
  es.append((k,v));prev=k
 assert i==len(b) and encode(level,es)==b
 return level,es
def build(rows):
 nodes={};layers=[]
 entries=[(k,b'\x00'+v) for k,v in rows];level=0
 while entries:
  out=[];cur=[];size=0;layer=[]
  def flush():
   nonlocal cur,size
   if not cur:return
   b=encode(level,cur);h=H(b);assert parse(b)==(level,cur)
   nodes[h]=b;layer.append(h);out.append((cur[0][0],(h,len(b))));cur=[];size=0
  for k,v in entries:
   w=len(k)+2+(34 if level else len(v));cur.append((k,v));size+=w
   if size>=32768 or size>=1024 and (level==0 or len(cur)>1) and ends(k,w,level):flush()
  flush();layers.append(layer)
  if len(out)==1:return out[0][1][0],nodes,layers
  entries=out;level+=1
 return bytes(32),nodes,layers
def recipe(old,new):
 # Hypothetical selected leaf recipe only when exact key vector unchanged.
 # Includes old and new identities plus actual delta bytes and output size.
 ol,a=parse(old);nl,b=parse(new)
 if ol or nl or [k for k,_ in a]!=[k for k,_ in b]:return None
 changed=[(i,v) for i,((_,before),(_,v)) in enumerate(zip(a,b)) if before!=v]
 q=bytearray(b'VR1\x00'+H(old)+H(new)+u(len(new))+u(len(changed)))
 for i,v in changed:q+=u(i)+u(len(v))+v
 # Independently reconstruct from bound old leaf; require exact target bytes.
 x=bytes(q);assert x[:4]==b'VR1\x00' and x[4:36]==H(old) and x[36:68]==H(new);i=68
 n,i=du(x,i);cnt,i=du(x,i);prev=-1;rows=list(a)
 for _ in range(cnt):
  j,i=du(x,i);z,i=du(x,i);assert prev<j<len(rows) and i+z<=len(x)
  rows[j]=(rows[j][0],x[i:i+z]);i+=z;prev=j
 assert i==len(x)
 v=encode(0,rows);assert len(v)==n and H(v)==x[36:68] and v==new
 return x
def keyvector(b): return tuple(k for k,_ in parse(b)[1])
def measure(rows,edits,base):
 oldroot,oldnodes,oldlayers=base
 rr=list(rows); changed=[]
 for idx,val in edits:
  rr[idx]=(rr[idx][0],val)
 newroot,newnodes,newlayers=build(rr);assert oldroot!=newroot
 newids=set(newnodes)-set(oldnodes);wire=sum(len(newnodes[h]) for h in newids)
 prior={keyvector(oldnodes[h]):h for h in oldlayers[0]}
 leafids=set(newlayers[0])&newids;leafbytes=sum(len(newnodes[h]) for h in leafids);rec=0;virt=0
 for h in leafids:
  n=newnodes[h];old=prior.get(keyvector(n));q=recipe(oldnodes[old],n) if old else None
  if q is not None and len(q)<len(n):rec+=len(q);virt+=1
  else:rec+=len(n)
 upper=wire-leafbytes
 return dict(newRoot=newroot.hex(),newNodes=len(newids),newLeafNodes=len(leafids),canonicalNewWireBytes=wire,canonicalNewLeafBytes=leafbytes,canonicalUpperBytes=upper,exactReconstructedRecipes=virt,recipeAndMaterializedLeavesBytes=rec,hypotheticalTotalWireBytes=rec+upper,ratio=(rec+upper)/wire)
root=pathlib.Path(sys.argv[1]);out=[]
for family,n in [('src/cmd/compile/internal/ssa',50000),('src/cmd/compile/internal/types2',25000)]:
 vals=[];src=hashlib.sha256()
 for f in sorted((root/family).rglob('*.go')):
  for line in f.read_bytes().splitlines():
   if not line or len(line)>1024:continue
   vals.append(line);src.update(u(len(line)));src.update(line)
   if len(vals)==n:break
  if len(vals)==n:break
 assert len(vals)==n,(family,len(vals))
 rows=[(f'record/{i*2:09d}'.encode(),v) for i,v in enumerate(vals)]
 base=build(rows);assert build(sorted(list(reversed(rows))))[0]==base[0]
 item=dict(family=family,count=n,sourceSHA=src.hexdigest(),baseRoot=base[0].hex(),baseNodes=len(base[1]),baseBytes=sum(map(len,base[1].values())),cases=[])
 for k in (20,100,1000):
  for pattern in ('scatter','dense'):
   idxs=[i*(n-1)//(k-1) for i in range(k)] if pattern=='scatter' else list(range(n//3,n//3+k))
   for typ in ('same','variable'):
    es=[]
    for i in idxs:
     v=vals[i]
     v=bytes([v[0]^1])+v[1:] if typ=='same' else v[:max(1,len(v)//2)] if len(v)>1 else v+b'x'
     assert 0<len(v)<=1024;es.append((i,v))
    item['cases'].append(dict(count=k,pattern=pattern,edit=typ,**measure(rows,es,base)))
 out.append(item)
print(json.dumps(out,indent=2))
