"""Independent LevelDB physical log frame, MANIFEST version edit and uncompressed SST replay."""
import pathlib,sys,json,struct,hashlib
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4707/out/source.json'));sha=lambda b:hashlib.sha256(b).hexdigest()
T=[]
for i in range(256):
 c=i
 for _ in range(8):c=(c>>1)^0x82f63b78 if c&1 else c>>1
 T.append(c)
def crc(b):
 c=0xffffffff
 for x in b:c=T[(c^x)&255]^(c>>8)
 return c^0xffffffff
def mask(v):return (((v>>15)|(v<<17)) +0xa282ead8)&0xffffffff
def var(b,i):
 n=0
 for j in range(10):
  x=b[i];i+=1;n|=(x&127)<<(7*j)
  if x<128:assert j<9 or x<=1;return n,i
 raise ValueError('varint')
def field(b,i):
 n,i=var(b,i);assert n<=len(b)-i;return b[i:i+n],i+n
def logs(b):
 i=0;parts=[];records=[];receipts=[]
 while i<len(b):
  remain=32768-i%32768
  if remain<7:
   assert not any(b[i:i+remain]);i+=remain;continue
  assert len(b)-i>=7;ex,n,t=struct.unpack_from('<IHB',b,i);assert n<=remain-7 and n<=len(b)-i-7
  p=b[i+7:i+7+n];assert t in (1,2,3,4) and ex==mask(crc(bytes([t])+p));receipts.append(dict(offset=i,bytes=n,type=t,sha=sha(p)));i+=7+n
  if t==1:assert not parts;records.append(p)
  elif t==2:assert not parts;parts=[p]
  elif t==3:assert parts;parts.append(p)
  else:assert parts;parts.append(p);records.append(b''.join(parts));parts=[]
 assert not parts;return records,receipts
def ik(s):
 assert len(s)>=8;v=struct.unpack_from('<Q',s,len(s)-8)[0];assert v&255 in (0,1);return s[:-8],v>>8,v&255
def edit(b):
 i=0;ed=[]
 while i<len(b):
  tag,i=var(b,i)
  if tag==1:k,i=field(b,i);ed.append((tag,k.decode()))
  elif tag in (2,3,4,9):n,i=var(b,i);ed.append((tag,n))
  elif tag==5:l,i=var(b,i);k,i=field(b,i);ed.append((tag,l,k.hex()))
  elif tag==6:l,i=var(b,i);n,i=var(b,i);ed.append((tag,l,n))
  elif tag==7:
   l,i=var(b,i);n,i=var(b,i);size,i=var(b,i);a,i=field(b,i);z,i=field(b,i);ik(a);ik(z);ed.append((tag,l,n,size,a.hex(),z.hex()))
  else:raise ValueError(tag)
 return ed
def snappy(b):
 size,i=var(b,0);o=bytearray()
 while i<len(b):
  t=b[i];i+=1;kind=t&3
  if kind==0:
   n=t>>2
   if n<60:n+=1
   else:
    count=n-59;assert count<=4 and i+count<=len(b);n=int.from_bytes(b[i:i+count],'little')+1;i+=count
   assert n<=len(b)-i and n<=size-len(o);o.extend(b[i:i+n]);i+=n
  else:
   if kind==1:n=4+((t>>2)&7);assert i<len(b);off=((t&224)<<3)|b[i];i+=1
   elif kind==2:n=1+(t>>2);assert i+2<=len(b);off=int.from_bytes(b[i:i+2],'little');i+=2
   else:n=1+(t>>2);assert i+4<=len(b);off=int.from_bytes(b[i:i+4],'little');i+=4
   assert off and off<=len(o) and n<=size-len(o)
   while n:
    take=min(n,off);o.extend(o[len(o)-off:len(o)-off+take]);n-=take
 assert len(o)==size;return bytes(o)
def block(b,off,n):
 assert off+n+5<=len(b);x=b[off:off+n];t=b[off+n];assert t in (0,1) and struct.unpack_from('<I',b,off+n+1)[0]==mask(crc(x+bytes([t])));return snappy(x) if t==1 else x
def entries(b):
 nr=struct.unpack_from('<I',b,len(b)-4)[0];end=len(b)-4-4*nr;assert nr and end>=0;i=0;prev=b'';out=[];offsets=[]
 restarts=list(struct.unpack_from('<'+'I'*nr,b,end));assert restarts[0]==0 and all(a<c for a,c in zip(restarts,restarts[1:]))
 while i<end:
  at=i;shared,i=var(b,i);ks,i=var(b,i);vs,i=var(b,i);assert shared<=len(prev) and ks+vs<=end-i;k=prev[:shared]+b[i:i+ks];v=b[i+ks:i+ks+vs];i+=ks+vs
  if shared==0:offsets.append(at)
  out.append((k,v));prev=k
 assert i==end and all(q in offsets or q==0 and not out for q in restarts);return out
def handle(b,i):
 a,i=var(b,i);n,i=var(b,i);return a,n,i
def table(b):
 assert len(b)>=48 and struct.unpack_from('<Q',b,len(b)-8)[0]==0xdb4775248b80fb57
 f=b[-48:-8];mo,mn,i=handle(f,0);io,inn,i=handle(f,i);assert not any(f[i:]);metadata=entries(block(b,mo,mn));idx=entries(block(b,io,inn));assert not metadata
 rows=[];receipts=[]
 for k,v in idx:
  at,n,j=handle(v,0);assert j==len(v);x=block(b,at,n);data=entries(x);receipts.append(dict(offset=at,bytes=n,decodedBytes=len(x),codec=b[at+n],rows=len(data),sha=sha(x)));rows.extend((ik(k),v) for k,v in data)
 return rows,receipts
def batch(b):
 assert len(b)>=12;seq,count=struct.unpack_from('<QI',b);i=12;rows=[]
 for j in range(count):
  t=b[i];i+=1;assert t in (0,1);k,i=field(b,i);v=b''
  if t==1:v,i=field(b,i)
  rows.append(((k,seq+j,t),v))
 assert i==len(b);return rows
out=[]
for r in src['rows']:
 p=root/r['profile'];sources={f['name']:(p/f['name']).read_bytes() for f in r['files']}
 for f in r['files']:assert sha(sources[f['name']])==f['sha']
 current=sources['CURRENT'].decode();assert current.endswith('\n') and current.count('\n')==1;mf=current[:-1];records,fr=logs(sources[mf]);files={};settings={};edits=[]
 for rec in records:
  es=edit(rec);edits.append(es)
  for x in es:
   if x[0] in (1,2,3,4,9):settings[x[0]]=x[1]
   elif x[0]==6:files.pop((x[1],x[2]),None)
   elif x[0]==7:files[(x[1],x[2])]=x
 assert settings[1]=='leveldb.BytewiseComparator' and all(k in settings for k in (2,3,4))
 data=[];tables=[];wal=[]
 for (level,num),x in sorted(files.items()):
  name=f'{num:06}.ldb';b=sources[name];assert len(b)==x[3];rows,br=table(b);assert rows and (rows[0][0]==ik(bytes.fromhex(x[4]))) and (rows[-1][0]==ik(bytes.fromhex(x[5])));data+=rows;tables.append(dict(level=level,number=num,bytes=len(b),entries=len(rows),blocks=br,sha=sha(b)))
 for name,b in sorted(sources.items()):
  if not name.endswith('.log'):continue
  num=int(name[:-4]);assert num>=settings[2] or num==settings.get(9,0)
  rec,frames=logs(b);items=[batch(x) for x in rec];data.extend(x for a in items for x in a);wal.append(dict(number=num,frames=frames,batches=[dict(sequence=a[0][0][1] if a else 0,rows=len(a),sha=sha(rec[i])) for i,a in enumerate(items)]))
 latest={}
 for (k,seq,t),v in data:
  assert k not in latest or latest[k][0]!=seq
  if k not in latest or latest[k][0]<seq:latest[k]=(seq,t,v)
 h=hashlib.sha256();count=logical=0
 for k,(seq,t,v) in sorted(latest.items()):
  if t==0:continue
  h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v);count+=1;logical+=len(k)+len(v)
 assert count==r['count'] and logical==r['logicalBytes'] and h.hexdigest()==r['logicalSHA']
 out.append(dict(profile=r['profile'],manifest=mf,manifestFrames=fr,manifestEdits=edits,settings=settings,tables=tables,wal=wal,allVersionRows=len(data),logicalCount=count,logicalBytes=logical,logicalSHA=h.hexdigest()))
print(json.dumps(dict(rows=out),separators=(',',':')))
