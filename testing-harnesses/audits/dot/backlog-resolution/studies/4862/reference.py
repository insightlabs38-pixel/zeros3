import pathlib,sys,json,struct,csv,hashlib,collections,decimal
from decimal import Decimal
decimal.getcontext().prec=1500
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);header=g['header'];items=g['items'];tuplehead=g['tuplehead'];root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4861/out/source.json'))
for f in m['files']:assert sha((root/f['file']).read_bytes())==f['sourceSHA']
counts=collections.Counter()
def num(b):
 h=struct.unpack_from('<H',b)[0];f=h&0xc000
 assert f!=0xc000
 if f==0x8000:s=0x4000 if h&0x2000 else 0;scale=(h&0x1f80)>>7;w=(h&0x3f)-(64 if h&64 else 0);at=2
 else:s=f;scale=h&0x3fff;w=struct.unpack_from('<h',b,2)[0];at=4
 ds=list(struct.unpack('<'+'H'*((len(b)-at)//2),b[at:]));assert all(x<10000 for x in ds)
 v=0
 for x in ds:v=v*10000+x
 d=Decimal(v).scaleb(4*(w-len(ds)+1)) if ds else Decimal(0)
 if s:d=-d
 d=d.quantize(Decimal(1).scaleb(-scale));wire=struct.pack('>HhHH',len(ds),w,s,scale)+struct.pack('>'+'H'*len(ds),*ds);return d,wire
def field(b):return struct.pack('<I',len(b))+b
def parse(p,rootFlag=False):
 v=struct.unpack_from('<I',p)[0];n=v&0x0fffffff;flags=v>>28;assert flags in (2,4,5) and (flags!=5 or rootFlag and n==1);obj=flags==2;nn=n*2 if obj else n;data=4+nn*4;assert data<=len(p);at=0;values=[];enc=[];counts['object' if obj else 'array']+=1
 for i in range(nn):
  h=struct.unpack_from('<I',p,4+i*4)[0];typ=h>>28&7;length=h&0x0fffffff;end=length if h&0x80000000 else at+length;assert at<=end<=len(p)-data;counts['offset' if h&0x80000000 else 'length']+=1
  b=p[data+at:data+end];counts['entry']+=1
  if typ==0:val=b.decode();e=b'\3'+field(b)
  elif typ==1:
   pad=(-at)%4;assert len(b)>=pad+4 and all(x==0 for x in b[:pad]);b=b[pad:];size=struct.unpack_from('<I',b)[0];assert size&3==0 and size>>2==len(b);val,wire=num(b[4:]);e=b'\4'+field(wire)
  elif typ in (2,3,4):assert not b;val={2:False,3:True,4:None}[typ];e=bytes(({2:1,3:2,4:0}[typ],))
  else:
   assert typ==5;pad=(-at)%4;assert all(x==0 for x in b[:pad]);val,e=parse(b[pad:])
  if obj and i<n:assert typ==0
  values.append(val);enc.append(e);at=end
 assert data+at==len(p)
 if obj:
  keys=values[:n];assert keys==sorted(keys,key=lambda s:(len(s.encode()),s.encode())) and len(set(keys))==n
  return dict(zip(keys,values[n:])),b'\6'+struct.pack('<I',n)+b''.join(enc[:n])+b''.join(enc[n:])
 if flags==5:return values[0],enc[0]
 return values,b'\5'+struct.pack('<I',n)+b''.join(enc)
p=(root/'heap.bin').read_bytes();data={}
for b in range(len(p)//8192):
 page=p[b*8192:(b+1)*8192];h=header(page,b)
 if not h:continue
 for x in items(page,h):
  if x['lp_flags']!=1:continue
  th,q,n=tuplehead(page,x['lp_off'],x['lp_len']);assert n==2;at=th['t_hoff'];key=q[at:at+4];at+=4
  if th['t_bits'] and th['t_bits'][1]=='0':value=None;e=None
  else:
   if q[at]&1:n=q[at]>>1;raw=q[at+1:at+n];at+=n
   else:at=(at+3)//4*4;n=struct.unpack_from('<I',q,at)[0];assert n&3==0;n>>=2;raw=q[at+4:at+n];at+=n
   value,e=parse(raw,True)
  assert at==len(q);data[f"({b},{x['lp']})"]=(key[::-1].hex(),value,e)
rows=list(csv.reader(open(root/'oracle.csv')))[1:];hash=hashlib.sha256();nulls=0
for r in rows:
 key,value,e=data[r[0]];assert key==r[1]
 if r[2]=='-':assert e is None;hash.update(b'\0');nulls+=1
 else:
  raw=bytes.fromhex(r[2]);assert raw[0]==1;oracle=json.loads(raw[1:],parse_float=Decimal,parse_int=Decimal);assert value==oracle,(r,value,oracle);hash.update(b'\1'+field(e))
print(json.dumps(dict(sourceSHA=sha(p),sourceBytes=len(p),rows=len(rows),nulls=nulls,counts=dict(counts),digest=hash.hexdigest()),separators=(',',':')))
