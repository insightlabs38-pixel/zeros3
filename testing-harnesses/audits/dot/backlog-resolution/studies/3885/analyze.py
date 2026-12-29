"""Actual branch-local historical locator, exact physical SQLite reconstruction."""
import hashlib,json,pathlib,random,struct,sys,zlib
base=pathlib.Path(sys.argv[1])
studies=pathlib.Path(__file__).resolve().parents[1]
meta=json.loads((studies/'3873/out/producer.json').read_text())['roots']
prior=json.loads((studies/'3873/out/result.json').read_text())
sha=lambda b:hashlib.sha256(b).hexdigest()
p16=lambda n:struct.pack('<H',n)
p32=lambda n:struct.pack('<I',n)
u16=lambda b,o:struct.unpack_from('<H',b,o)[0]
u32=lambda b,o:struct.unpack_from('<I',b,o)[0]
roots=[];bodies={}
for r in meta:
 b=(base/'zs-dag3873-a'/f"root{r['id']:03}.sqlite").read_bytes()
 assert len(b)==r['bytes'] and sha(b)==r['sha'] and len(b)%4096==0
 row=[]
 for o in range(0,len(b),4096):
  v=b[o:o+4096];h=hashlib.sha256(v).digest();assert bodies.setdefault(h,v)==v;row.append(h)
 roots.append(row)
G=len(roots);P=max(map(len,roots));counts=list(map(len,roots));parents=[r['parent'] for r in meta]
assert G==97
def orig(g,p):return roots[g][p] if p<counts[g] else None
segments=[]
for g,p in enumerate(parents):
 if not segments or p!=g-1:segments.append([g,1,p])
 else:segments[-1][1]+=1
S=len(segments);assert S==6 and all(n<=65535 for _,n,_ in segments)
def seg(g):return next(i for i,(start,n,_) in enumerate(segments) if start<=g<start+n)
events=[]
for p in range(P):
 rows=[[] for _ in segments]
 for g in range(G):
  h=orig(g,p);old=orig(parents[g],p) if parents[g]>=0 else None
  if h is not None and h!=old:
   j=seg(g);rows[j].append((g-segments[j][0],h))
 events.append(rows)
assert sum(len(x) for r in events for x in r)==prior['actual_events']
def build(mode):
 # A segment is a contiguous single-parent chain; its initial parent is
 # referenced explicitly. Count, parent, offsets and masks are parsed from bytes.
 header=b'TSG1'+p16(G)+p16(P)+p16(S)+b''.join(map(p16,counts))+b''.join(p16(start)+p16(n)+p16(anchor+1) for start,n,anchor in segments)
 directory=bytearray();payload=bytearray();mask_width=(S+7)//8
 for byseg in events:
  directory.extend(p32(len(payload)))
  mask=sum(1<<j for j,row in enumerate(byseg) if row)
  if mode=='scan':payload.extend(mask.to_bytes(mask_width,'little'))
  else:
   # Fixed per-segment offsets, absent segments use sentinel. Account exact bytes.
   off=0
   for j,row in enumerate(byseg):
    payload.extend(p16(off if row else 65535))
    if row:off+=(segments[j][1]+7)//8+32*len(row)
   assert off<65535
  for j,row in enumerate(byseg):
   if not row:continue
   width=(segments[j][1]+7)//8
   bits=sum(1<<g for g,h in row)
   payload.extend(bits.to_bytes(width,'little'));payload.extend(b''.join(h for g,h in row))
 directory.extend(p32(len(payload)))
 wire=header+directory+payload;hlen=len(header);data=hlen+4*(P+1)
 def parameters(j):
  at=10+2*G+6*j
  return u16(wire,at),u16(wire,at+2),u16(wire,at+4)-1
 def locate_segment(g):
  for j in range(S):
   start,n,_=parameters(j)
   if start<=g<start+n:return j
  raise AssertionError
 def get(g,p):
  assert wire[:4]==b'TSG1' and (u16(wire,4),u16(wire,6),u16(wire,8))==(G,P,S)
  if p>=u16(wire,10+2*g):return None,0,0
  begin=data+u32(wire,hlen+4*p);end=data+u32(wire,hlen+4*(p+1));steps=0;skipped=0
  while g>=0:
   j=locate_segment(g);start,n,anchor=parameters(j);steps+=1
   if mode=='scan':
    bits=int.from_bytes(wire[begin:begin+mask_width],'little');at=begin+mask_width
    present=bool(bits>>j&1)
    if present:
     for k in range(j):
      if bits>>k&1:
       _,kn,_=parameters(k);kw=(kn+7)//8;m=int.from_bytes(wire[at:at+kw],'little');at+=kw+32*m.bit_count();skipped+=1
   else:
    off=u16(wire,begin+2*j);present=off!=65535;at=begin+2*S+off
   if present:
    width=(n+7)//8
    assert at+width<=end
    bits=int.from_bytes(wire[at:at+width],'little')
    prefix=bits&((1<<(g-start+1))-1)
    if prefix:
     rank=prefix.bit_count()-1;o=at+width+32*rank;assert o+32<=end
     return bytes(wire[o:o+32]),steps,skipped
   g=anchor
  raise AssertionError
 return wire,get
def lineage(g):
 a=[]
 while g>=0:a.append(g);g=parents[g]
 return a[::-1]
rng=random.Random(3873)
query=[(rng.randrange(G),rng.randrange(P)) for _ in range(12000)]
hx=[(g,p) for g in [16,32,48,64,80,96] for p in [rng.randrange(P) for _ in range(64)]]
report={'segments':segments,'positions':sum(counts),'events':prior['actual_events'],'previous_global_mask':prior['formats']['mask'],'variants':{}}
for mode in ('scan','directory'):
 wire,get=build(mode);allsteps=allskip=0
 for g,root in enumerate(roots):
  h=hashlib.sha256()
  for p in range(P):
   v,n,k=get(g,p);allsteps+=n;allskip+=k;assert v==orig(g,p),(mode,g,p)
   if v is not None:h.update(bodies[v])
  assert h.hexdigest()==meta[g]['sha']
 qsteps=qskip=hsteps=hskip=0
 for g,p in query:
  v,n,k=get(g,p);qsteps+=n;qskip+=k;assert v==orig(g,p)
 for g,p in hx:
  for a in lineage(g):
   v,n,k=get(a,p);hsteps+=n;hskip+=k;assert v==orig(a,p)
 report['variants'][mode]={'raw':len(wire),'zlib3':len(zlib.compress(wire,3)),'sha':sha(wire),'full_segment_probes':allsteps,'full_skipped_segment_masks':allskip,'point_segment_probes':qsteps,'point_skipped_segment_masks':qskip,'history_segment_probes':hsteps,'history_skipped_segment_masks':hskip}
print(json.dumps(report,sort_keys=True,separators=(',',':')))
