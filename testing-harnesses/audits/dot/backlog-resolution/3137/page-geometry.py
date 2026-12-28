import pathlib,sys,json,hashlib,struct
def sha(b):return hashlib.sha256(b).hexdigest()
class Compact:
 def __init__(self,b):self.b=b;self.i=0;self.n=0
 def take(self,n):
  assert 0<=n<=len(self.b)-self.i
  p=self.b[self.i:self.i+n];self.i+=n;return p
 def byte(self):return self.take(1)[0]
 def uv(self):
  v=0
  for k in range(10):
   x=self.byte();v|=(x&127)<<(7*k)
   if not x&128:return v
  raise ValueError('varint')
 def val(self,t,depth=0,item=False):
  self.n+=1;assert self.n<5_000_000 and depth<64
  if t in (1,2):return (self.byte()==1) if item else t==1
  if t==3:return int.from_bytes(self.take(1),'little',signed=True)
  if t in (4,5,6):
   v=self.uv();return (v>>1)^-(v&1)
  if t==7:return struct.unpack('<d',self.take(8))[0]
  if t==8:return self.take(self.uv())
  if t in (9,10):
   h=self.byte();n=h>>4;et=h&15
   if n==15:n=self.uv()
   assert n<2_000_000
   return [self.val(et,depth+1,True) for _ in range(n)]
  if t==11:
   n=self.uv()
   if not n:return []
   h=self.byte();assert n<2_000_000
   return [(self.val(h>>4,depth+1,True),self.val(h&15,depth+1,True)) for _ in range(n)]
  if t==12:
   out={};last=0
   while True:
    h=self.byte()
    if not h:return out
    delta,ty=h>>4,h&15;last=last+delta if delta else self.val(4,depth+1)
    assert last not in out;out[last]=self.val(ty,depth+1)
  raise ValueError(t)
root=pathlib.Path(sys.argv[1]);sources=json.load(open('studies/3136/out/result.json'));receipts=[]
for group in (262144,):
 for mode in ('fixed256k','cdc64k','fixed1m','cdc-default'):
  natural={};fixed={};payloads={};complete={};base_payload=None;by_col={};rows=[]
  for s in [x for x in sources if x['mode']==mode and x['group_size']==group]:
   b=(root/s['file']).read_bytes();assert sha(b)==s['wire_sha'] and b[:4]==b[-4:]==b'PAR1';foot=struct.unpack('<I',b[-8:-4])[0];r=Compact(b[-8-foot:-8]);f=r.val(12);assert r.i==foot;parts=[];pages=[]
   for gi,rg in enumerate(f[4]):
    for ci,c in enumerate(rg[1]):
     md=c[3];off,n=c[4],c[5];assert 4<=off<=len(b)-n
     q=Compact(b[off:off+n]);idx=q.val(12);assert q.i==n;prev=0
     for j,loc in enumerate(idx[1]):
      a,z,row=loc[1],loc[2],loc[3];assert 4<=a<=len(b)-z and row>=prev;prev=row
      q=Compact(b[a:a+z]);ph=q.val(12);body=b[a+q.i:a+z];assert len(body)==ph[3]
      parts.append((a,a+z));pages.append((ci,sha(body),len(body),sha(b[a:a+z]),z))
   at=0
   for a,z in sorted(parts):
    assert at<=a
    if a>at:p=b[at:a];natural[sha(p)]=len(p)
    p=b[a:z];natural[sha(p)]=len(p);at=z
   if at<len(b):p=b[at:];natural[sha(p)]=len(p)
   for a in range(0,len(b),65536):p=b[a:a+65536];fixed[sha(p)]=len(p)
   ps={x[1]:x[2] for x in pages};shared=sum(n for k,n in ps.items() if base_payload and k in base_payload)
   if base_payload is None:base_payload=ps
   for ci,key,n,pkey,full in pages:
    payloads[key]=n;complete[pkey]=full;by_col.setdefault(ci,{})[key]=n
   rows.append(dict(file=s['file'],pages=len(pages),geometry_pages=sum(x[0]==2 for x in pages),unique_payload=sum(ps.values()),shared_with_base=shared,cumulative_natural=sum(natural.values()),cumulative_fixed64k=sum(fixed.values()),cumulative_page_payload=sum(payloads.values()),cumulative_geometry_payload=sum(by_col[2].values()),cumulative_page_full=sum(complete.values())))
  receipts.append(dict(mode=mode,group_size=group,rows=rows))
print(json.dumps(receipts,indent=2))
