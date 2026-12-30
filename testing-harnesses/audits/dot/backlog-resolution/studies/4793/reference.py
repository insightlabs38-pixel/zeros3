"""PostgreSQL 17 original page checksum/header/heap tuple physical receipt."""
import pathlib,sys,struct,hashlib,json,csv,collections
sha=lambda b:hashlib.sha256(b).hexdigest();BASE=[0x5B1F36E9,0xB8525960,0x02AB50AA,0x1DE66D2A,0x79FF467A,0x9BB9F8A3,0x217E7CD2,0x83E13D2C,0xF8D4474F,0xE39EB970,0x42C6AE16,0x993216FA,0x7B093B5D,0x98DAFF3C,0xF718902A,0x0B1C9CDB,0xE58F764B,0x187636BC,0x5D7B3BB1,0xE73DE7DE,0x92BEC979,0xCCA6C0B2,0x304A0979,0x85AA43D4,0x783125BB,0x6CA8EAA2,0xE407EAC6,0x4B5CFC3E,0x9FBF8C76,0x15CA20BE,0xF2CA9FD3,0x959BD756]
def checksum(p,block):
 assert len(p)==8192;b=bytearray(p);b[8:10]=b'\0\0';s=BASE.copy();values=struct.unpack('<2048I',b)
 for i,v in enumerate(values):j=i%32;x=s[j]^v;s[j]=((x*16777619)&0xffffffff)^(x>>17)
 for _ in range(2):
  for j,x in enumerate(s):s[j]=((x*16777619)&0xffffffff)^(x>>17)
 x=block
 for v in s:x^=v
 return x%65535+1
def header(p,block):
 if not any(p):return None
 hi,lo,c,flags,lower,upper,special,ver,prune=struct.unpack_from('<II6HI',p);assert 24<=lower<=upper<=special<=8192 and (lower-24)%4==0 and ver==8196 and flags&~7==0;assert c==checksum(p,block)
 return dict(lsn=f'{hi:X}/{lo:X}',checksum=c,flags=flags,lower=lower,upper=upper,special=special,pagesize=ver&0xff00,version=ver&255,prune_xid=prune)
def items(p,h):
 out=[];ranges=[]
 for i in range(24,h['lower'],4):
  v=struct.unpack_from('<I',p,i)[0];off=v&32767;flag=(v>>15)&3;n=v>>17;lp=(i-24)//4+1
  if n:assert h['upper']<=off<off+n<=h['special'];ranges.append((off,off+n))
  if flag==0:assert off==n==0
  if flag==2:assert n==0 and 1<=off<=(h['lower']-24)//4
  if flag==1:assert n>0
  out.append(dict(lp=lp,lp_off=off,lp_flags=flag,lp_len=n))
 for a,b in zip(sorted(ranges),sorted(ranges)[1:]):assert a[1]<=b[0]
 return out
def tuplehead(p,off,n):
 q=p[off:off+n];xmin,xmax,field3,hi,lo,tid,mask2,mask,hoff=struct.unpack_from('<IIIHHHHHB',q);assert 23<=hoff<=len(q) and hoff%8==0;attrs=mask2&2047;bits=None
 if mask&1:bits=''.join(str((q[23+j//8]>>(j%8))&1) for j in range(((attrs+7)//8)*8));assert 23+(attrs+7)//8<=hoff
 return dict(t_xmin=xmin,t_xmax=xmax,t_field3=field3,t_ctid=f'({(hi<<16)|lo},{tid})',t_infomask2=mask2,t_infomask=mask,t_hoff=hoff,t_bits=bits,raw_md5=hashlib.md5(q[hoff:]).hexdigest()),q,attrs

def decode(q,attrs,h):
 assert attrs==5;at=h['t_hoff'];bits=h['t_bits'];out=[]
 for j,fmt in enumerate(('<q','<i','<h','<B',None)):
  if bits is not None and bits[j]=='0':out.append(None);continue
  if fmt:
   size=struct.calcsize(fmt);at=(at+size-1)//size*size;v=struct.unpack_from(fmt,q,at)[0];at+=size;out.append(bool(v) if j==3 else v)
  else:
   f=q[at]
   if f&1:
    n=f>>1;assert n>0 and at+n<=len(q);out.append(q[at+1:at+n].decode());at+=n
   else:
    at=(at+3)//4*4;v=struct.unpack_from('<I',q,at)[0];assert v&3==0;n=v>>2;assert n>=4 and at+n<=len(q);out.append(q[at+4:at+n].decode());at+=n
 assert at==len(q);return out
root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4792/out/source.json')):
 base=root/a['stage'];known={x['file']:x for x in a['files']};stage=dict(stage=a['stage'],relations=[],heapFlags={},physicalTuples=0,visibleChecked=0);heapRows={};flags=collections.Counter()
 for name,x in known.items():
  f=base/name;b=f.read_bytes();assert sha(b)==x['sourceSHA'];
  if not name.endswith('.bin'):continue
  assert len(b)%8192==0;pages=[];oracle=base/(name[:-4]+'-pages.csv');external=list(csv.DictReader(open(oracle))) if oracle.exists() else []
  if external:assert len(external)==len(b)//8192
  heapOracle=list(csv.DictReader(open(base/'heap-items.csv'))) if name=='heap.bin' else [];o={(int(v['b']),int(v['lp'])):v for v in heapOracle};
  for j in range(len(b)//8192):
   p=b[j*8192:(j+1)*8192];h=header(p,j);r=dict(block=j,sha=sha(p),header=h)
   if external:
    q=external[j];assert int(q['b'])==j and h is not None
    for k,v in h.items():
     if k=='checksum':assert (int(q['computed'])&65535)==v # buffer header checksum may be stale/zero
     elif k=='lsn':assert q[k].upper()==v
     else:assert int(q[k])==v,(a['stage'],name,j,k,q[k],v)
   if name=='heap.bin':
    rows=items(p,h);r['items']=len(rows)
    for v in rows:
     q=o.pop((j,v['lp']));assert all(int(q[k])==value for k,value in v.items());flags[v['lp_flags']]+=1
     if v['lp_flags']==1:
      th,raw,attrs=tuplehead(p,v['lp_off'],v['lp_len']);assert all((q[k] or None)==value if isinstance(value,str) or value is None else int(q[k])==value for k,value in th.items()),(a['stage'],j,v,q,th);stage['physicalTuples']+=1;heapRows[f'({j},{v["lp"]})']=decode(raw,attrs,th)
   pages.append(r)
  assert not o;stage['relations'].append(dict(name=name,bytes=len(b),sha=x['sourceSHA'],pages=pages))
 for q in csv.DictReader(open(base/'visible.csv')):
  expected=[int(q['k']),int(q['grp']),int(q['s']) if q['s']!='' else None,q['b']=='t' if q['b']!='' else None,q['label'] if q['label']!='' else None];assert heapRows[q['ctid']]==expected,(a['stage'],q,heapRows[q['ctid']]);stage['visibleChecked']+=1
 stage['heapFlags']=dict(flags);out.append(stage)
print(json.dumps(out,separators=(',',':')))
