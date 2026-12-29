"""Exact physical page history formats: transposed temporal runs vs roots/deltas."""
import hashlib,json,pathlib,random,struct,sys,zlib
from collections import Counter
base=pathlib.Path(sys.argv[1]);root=pathlib.Path(__file__).resolve().parents[1]
U16=struct.Struct('<H');U32=struct.Struct('<I')
def u32(x):return U32.pack(x)
def read_u32(buf,at):return U32.unpack_from(buf,at)[0]
def inspect(label,folder,receipts):
 pages=[];bodies={}
 for r in receipts:
  raw=(folder/f"cut{r['cut']:02}.sqlite").read_bytes()
  assert len(raw)==r['bytes'] and hashlib.sha256(raw).hexdigest()==r['sha']
  assert raw[:16]==b'SQLite format 3\x00'
  size=int.from_bytes(raw[16:18],'big');size=65536 if size==1 else size
  assert size==4096 and len(raw)%size==0
  row=[]
  for at in range(0,len(raw),size):
   b=raw[at:at+size];h=hashlib.sha256(b).digest()
   assert bodies.setdefault(h,b)==b;row.append(h)
  pages.append(row)
 G=len(pages);counts=list(map(len,pages));P=max(counts)
 # Every format stores generation count and page counts; offsets are real bytes.
 def header(magic):return magic+u32(G)+b''.join(map(u32,counts))
 full=header(b'TF00')+b''.join(b''.join(x) for x in pages)
 full_base=8+4*G;gen_offset=[full_base]
 for n in counts:gen_offset.append(gen_offset[-1]+n*32)
 assert gen_offset[-1]==len(full)
 def full_get(g,p):
  if p>=counts[g]:return None,0
  o=gen_offset[g]+p*32;return full[o:o+32],1
 # Per-page changepoints, two-byte generation ordinal; absence represented
 # by generation-specific page count, reappearance creates explicit record.
 runs=[];offset=[0]
 for p in range(P):
  prev=None;r=[]
  for g,row in enumerate(pages):
   h=row[p] if p<len(row) else None
   if h is not None and h!=prev:r.append(U16.pack(g)+h)
   prev=h
  b=b''.join(r);runs.append(b);offset.append(offset[-1]+len(b))
 temporal=header(b'TR00')+u32(P)+b''.join(map(u32,offset))+b''.join(runs)
 data_at=8+4*G+4+4*(P+1)
 def temporal_bounds(p):
  off=8+4*G+4+p*4;return data_at+read_u32(temporal,off),data_at+read_u32(temporal,off+4)
 def temporal_get(g,p):
  if p>=counts[g]:return None,0
  a,b=temporal_bounds(p);lo,hi=0,(b-a)//34;probes=0
  while lo<hi:
   m=(lo+hi)//2;probes+=1
   if U16.unpack_from(temporal,a+34*m)[0]<=g:lo=m+1
   else:hi=m
  assert lo>0
  at=a+34*(lo-1)+2;return temporal[at:at+32],probes
 def delta(period):
  blocks=[];off=[0]
  for g,row in enumerate(pages):
   if g%period==0:v=b''.join(row)
   else:
    prev=pages[g-1]
    v=b''.join(u32(p)+h for p,h in enumerate(row) if p>=len(prev) or prev[p]!=h)
   blocks.append(v);off.append(off[-1]+len(v))
  stream=header(b'TD00')+u32(period)+b''.join(map(u32,off))+b''.join(blocks)
  start=8+4*G+4+4*(G+1)
  def get(g,p):
   if p>=counts[g]:return None,0
   probes=0
   for i in range(g,g-g%period-1,-1):
    a=start+read_u32(stream,8+4*G+4+i*4);b=start+read_u32(stream,8+4*G+4+(i+1)*4)
    if i%period==0:
     probes+=1;h=stream[a+p*32:a+p*32+32];assert len(h)==32;return h,probes
    lo,hi=0,(b-a)//36
    while lo<hi:
     m=(lo+hi)//2;probes+=1
     if read_u32(stream,a+36*m)<p:lo=m+1
     else:hi=m
    if a+36*lo<b:
     probes+=1
     if read_u32(stream,a+36*lo)==p:return stream[a+36*lo+4:a+36*lo+36],probes
   raise AssertionError((g,p))
  return stream,get
 variants={'full':(full,full_get),'temporal-runs':(temporal,temporal_get)}
 for n in (4,8,G):variants[f'delta{n}']=delta(n)
 rng=random.Random(3870)
 random_q=[(rng.randrange(G),rng.randrange(P)) for _ in range(4096)]
 history_q=[rng.randrange(P) for _ in range(128)]
 changes=[(a,b) for a in range(G) for b in range(a+1,G)]
 result=dict(case=label,generations=G,page_counts=counts,unique_page_bodies=len(bodies),exact_changepoints=sum(len(x)//34 for x in runs),total_page_positions=sum(counts),formats={})
 for name,(raw,get) in variants.items():
  probes_root=0
  for g,row in enumerate(pages):
   h=hashlib.sha256()
   for p in range(P):
    got,probes=get(g,p);probes_root+=probes
    assert got==(row[p] if p<len(row) else None),(name,g,p)
    if got is not None:h.update(bodies[got])
   assert h.hexdigest()==receipts[g]['sha']
  probes_random=0
  for g,p in random_q:
   got,n=get(g,p);probes_random+=n;assert got==(pages[g][p] if p<counts[g] else None)
  hist=0
  for p in history_q:
   want=[pages[g][p] if p<counts[g] else None for g in range(G)]
   if name=='temporal-runs':
    a,b=temporal_bounds(p);rec=[(U16.unpack_from(temporal,j)[0],temporal[j+2:j+34]) for j in range(a,b,34)];hist+=len(rec)
    pos=0;current=None;got=[]
    for g in range(G):
     if pos<len(rec) and rec[pos][0]==g:current=rec[pos][1];pos+=1
     got.append(current if p<counts[g] else None)
   else:
    got=[]; 
    for g in range(G):
     v,n=get(g,p);hist+=n;got.append(v)
   assert got==want
  diffs=0;probes_diff=0
  for a,b in changes:
   actual=[]
   for p in range(P):
    x,n=get(a,p);y,m=get(b,p);probes_diff+=n+m
    if x!=y:actual.append(p)
   want=[p for p in range(P) if (pages[a][p] if p<counts[a] else None)!=(pages[b][p] if p<counts[b] else None)]
   assert actual==want;diffs+=len(actual)
  result['formats'][name]=dict(bytes=len(raw),zlib3=len(zlib.compress(raw,3)),sha=hashlib.sha256(raw).hexdigest(),full_generation_probes=probes_root,random_point_probes=probes_random,history_probe_or_run_rows=hist,pairwise_changed_page_probes=probes_diff,changed_pages_all_pairs=diffs)
 return result
old=json.loads((root/'3789/out/producer.json').read_text())
new=json.loads((root/'3870/out/producer.json').read_text())['cuts']
for label,folder,receipts in [('prior17',base/'zs-chain3789-a',old),('new13',base/'zs-temporal3870-a',new)]:
 print(json.dumps(inspect(label,folder,receipts),sort_keys=True,separators=(',',':')))
