"""Adaptive lineage event encoding on actual 97-root SQLite DAG."""
import hashlib,json,pathlib,random,struct,sys,zlib
base=pathlib.Path(sys.argv[1]);root=pathlib.Path(__file__).resolve().parents[1]
meta=json.loads((root/'3873/out/producer.json').read_text())['roots']
U16=struct.Struct('<H');U32=struct.Struct('<I')
u16=U16.pack;u32=U32.pack
def sha(b):return hashlib.sha256(b).hexdigest()
roots=[];bodies={}
for r in meta:
 b=(base/'zs-dag3873-a'/f"root{r['id']:03}.sqlite").read_bytes();assert len(b)==r['bytes'] and sha(b)==r['sha'] and len(b)%4096==0
 row=[]
 for i in range(0,len(b),4096):
  v=b[i:i+4096];h=hashlib.sha256(v).digest();assert bodies.setdefault(h,v)==v;row.append(h)
 roots.append(row)
G=len(roots);P=max(map(len,roots));width=(G+7)//8;assert G==97 and width==13
counts=list(map(len,roots));parents=[r['parent'] for r in meta]
anc=[]
for g,p in enumerate(parents):assert p<g;anc.append((1<<g)|(anc[p] if p>=0 else 0))
header=b'TPG2'+u32(G)+u32(P)+u16(width)+b''.join(map(u32,counts))+b''.join(struct.pack('<h',p) for p in parents)+b''.join(x.to_bytes(width,'little') for x in anc)
def ancestor(g,wire=header):
 o=14+4*G+2*G+g*width
 return int.from_bytes(wire[o:o+width],'little')
def page_count(g,wire):return U32.unpack_from(wire,14+4*g)[0]
def parent(g,wire):return struct.unpack_from('<h',wire,14+4*G+2*g)[0]
assert [ancestor(g) for g in range(G)]==anc
def orig(g,p):return roots[g][p] if p<counts[g] else None
per_page=[]
for p in range(P):
 v=[]
 for g in range(G):
  h=orig(g,p);old=orig(parents[g],p) if parents[g]>=0 else None
  if h is not None and h!=old:v.append((g,h))
 per_page.append(v)
def build_graph(mode):
 offsets=[];payload=bytearray();forms={'mask':0,'sparse':0}
 for events in per_page:
  offsets.append(len(payload))
  form=mode if mode!='adaptive' else ('mask' if width<2*len(events) else 'sparse')
  forms[form]+=1
  payload.append(1 if form=='mask' else 0)
  if form=='mask':
   mask=sum(1<<g for g,h in events);payload.extend(mask.to_bytes(width,'little'))
   payload.extend(b''.join(h for g,h in events))
  else:
   payload.extend(b''.join(u16(g)+h for g,h in events))
 offsets.append(len(payload))
 wire=header+b''.join(map(u32,offsets))+payload;data=len(header)+4*(P+1)
 def get(g,p):
  if p>=page_count(g,wire):return None,0
  start=data+U32.unpack_from(wire,len(header)+p*4)[0];end=data+U32.unpack_from(wire,len(header)+(p+1)*4)[0]
  a=ancestor(g,wire)
  if wire[start]==1:
   mask=int.from_bytes(wire[start+1:start+1+width],'little');match=mask&a;assert match
   ev=match.bit_length()-1;rank=(mask&((1<<ev)-1)).bit_count()
   at=start+1+width+32*rank;assert at+32<=end
   return bytes(wire[at:at+32]),1
  start+=1;count=(end-start)//34;lo,hi=0,count;probes=0
  while lo<hi:
   m=(lo+hi)//2;probes+=1
   if U16.unpack_from(wire,start+34*m)[0]<=g:lo=m+1
   else:hi=m
  for i in range(lo-1,-1,-1):
   ev=U16.unpack_from(wire,start+34*i)[0];probes+=1
   if a>>ev&1:return bytes(wire[start+34*i+2:start+34*i+34]),probes
  raise AssertionError((g,p))
 return wire,get,forms
def build_delta():
 offs=[];b=bytearray()
 for g,row in enumerate(roots):
  offs.append(len(b))
  if parents[g]<0:b.extend(b''.join(row))
  else:
   b.extend(b''.join(u16(p)+h for p,h in enumerate(row) if h!=orig(parents[g],p)))
 offs.append(len(b));wire=header+b''.join(map(u32,offs))+b;data=len(header)+4*(G+1)
 def get(g,p):
  if p>=page_count(g,wire):return None,0
  probes=0
  while g>=0:
   start=data+U32.unpack_from(wire,len(header)+4*g)[0];end=data+U32.unpack_from(wire,len(header)+4*(g+1))[0]
   if parent(g,wire)<0:
    assert start+32*(p+1)<=end;return bytes(wire[start+p*32:start+(p+1)*32]),probes+1
   lo,hi=0,(end-start)//34
   while lo<hi:
    m=(lo+hi)//2;probes+=1
    if U16.unpack_from(wire,start+34*m)[0]<p:lo=m+1
    else:hi=m
   if start+34*lo<end:
    probes+=1
    if U16.unpack_from(wire,start+34*lo)[0]==p:return bytes(wire[start+34*lo+2:start+34*lo+34]),probes
   g=parent(g,wire)
  raise AssertionError
 return wire,get,{}
offs=[len(header)]
for n in counts:offs.append(offs[-1]+32*n)
full=header+b''.join(b''.join(r) for r in roots)
def full_get(g,p):return (None,0) if p>=page_count(g,full) else (bytes(full[offs[g]+32*p:offs[g]+32*(p+1)]),1)
variants={'full':(full,full_get,{}),'parent-delta':build_delta()}
for mode in ('mask','sparse','adaptive'):variants[mode]=build_graph(mode)
def lineage(g):
 x=[]
 while g>=0:x.append(g);g=parents[g]
 return x[::-1]
rng=random.Random(3873)
query=[(rng.randrange(G),rng.randrange(P)) for _ in range(12000)]
hx=[(g,p) for g in [16,32,48,64,80,96] for p in [rng.randrange(P) for _ in range(64)]]
report=dict(roots=G,mask_width=width,page_counts=counts,actual_events=sum(map(len,per_page)),positions=sum(counts),distinct_page_bodies=len(bodies),formats={})
for name,(wire,get,forms) in variants.items():
 allp=0
 for g,row in enumerate(roots):
  h=hashlib.sha256()
  for p in range(P):
   v,n=get(g,p);allp+=n;assert v==orig(g,p),(name,g,p)
   if v is not None:h.update(bodies[v])
  assert h.hexdigest()==meta[g]['sha']
 probes=0;history_probes=0;hist_points=0
 for g,p in query:
  v,n=get(g,p);probes+=n;assert v==orig(g,p)
 for g,p in hx:
  values=[]
  for a in lineage(g):
   v,n=get(a,p);history_probes+=n;hist_points+=1;values.append(v)
  assert values==[orig(a,p) for a in lineage(g)]
 report['formats'][name]=dict(bytes=len(wire),zlib3=len(zlib.compress(wire,3)),sha=sha(wire),forms=forms,full_generation_probes=allp,random12000_probes=probes,history_probes=history_probes,history_points=hist_points)
print(json.dumps(report,sort_keys=True,separators=(',',':')))
