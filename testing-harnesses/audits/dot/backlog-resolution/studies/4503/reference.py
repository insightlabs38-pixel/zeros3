"""Independent actual recursive HDF5 Nbit atomic/array/compound/no-op tree."""
import pathlib,sys,json,hashlib
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
def parse(p,i):
 kind,size=p[i:i+2];i+=2;assert size>0
 if kind==1:
  order,prec,off=p[i:i+3];i+=3;assert order in (0,1) and prec>0 and prec+off<=size*8;return dict(kind=kind,size=size,order=order,prec=prec,off=off),i
 if kind==2:
  child,i=parse(p,i);assert size%child['size']==0;return dict(kind=kind,size=size,count=size//child['size'],child=child),i
 if kind==3:
  n=p[i];i+=1;members=[];ranges=[]
  for _ in range(n):off=p[i];i+=1;child,i=parse(p,i);assert off+child['size']<=size;ranges.append((off,off+child['size']));members.append((off,child))
  ranges.sort();assert all(a[1]<=b[0] for a,b in zip(ranges,ranges[1:]));return dict(kind=kind,size=size,members=members),i
 assert kind==4;return dict(kind=kind,size=size),i
def bits(t):
 if t['kind']==1:return t['prec']
 if t['kind']==2:return t['count']*bits(t['child'])
 if t['kind']==3:return sum(bits(v) for _,v in t['members'])
 return t['size']*8
class Reader:
 def __init__(self,b):self.v=int.from_bytes(b,'big');self.at=len(b)*8
 def get(self,n):self.at-=n;assert self.at>=0;return self.v>>self.at&((1<<n)-1)
def decode(t,r):
 kind=t['kind']
 if kind==1:return (r.get(t['prec'])<<t['off']).to_bytes(t['size'],'little' if t['order']==0 else 'big')
 if kind==2:return b''.join(decode(t['child'],r) for _ in range(t['count']))
 if kind==3:
  z=bytearray(t['size'])
  for off,c in t['members']:z[off:off+c['size']]=decode(c,r)
  return bytes(z)
 return r.get(t['size']*8).to_bytes(t['size'],'big')
class Writer:
 def __init__(self):self.v=0;self.n=0
 def put(self,x,n):assert 0<=x<1<<n;self.v=self.v<<n|x;self.n+=n
def encode(t,z,w):
 kind=t['kind'];assert len(z)==t['size']
 if kind==1:
  v=int.from_bytes(z,'little' if t['order']==0 else 'big');mask=(1<<t['prec'])-1;assert v&~(mask<<t['off'])==0;w.put(v>>t['off'],t['prec'])
 elif kind==2:
  c=t['child']
  for i in range(t['count']):encode(c,z[i*c['size']:(i+1)*c['size']],w)
 elif kind==3:
  for off,c in t['members']:encode(c,z[off:off+c['size']],w)
 else:w.put(int.from_bytes(z,'big'),t['size']*8)
rows=[]
for q in json.load(open('studies/4502/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];p=q['params'];assert p[0]==len(p) and p[1]==0;count=p[2];t,i=parse(p,3);assert i==len(p) and t['size']==q['elementBytes'];nb=count*bits(t);cs=[]
 for c in q['chunks']:
  z=b[c['offset']:c['offset']+c['wireBytes']];assert sha(z)==c['wireSHA'] and c['mask']==0
  if len(z)!=nb//8+1:
   assert not q['logicalExact'];cs.append(dict(coordinates=c['coordinates'],wireSHA=sha(z),wireBytes=len(z),rawSHA=c['rawSHA'],rawBytes=len(bytes.fromhex(c['rawHex'])),packedBits=nb,expectedWireBytes=nb//8+1,held=True));continue
  r=Reader(z);raw=b''.join(decode(t,r) for _ in range(count));assert r.v&((1<<r.at)-1)==0;assert sha(raw)==c['rawSHA'],(q['file'],c['coordinates']);w=Writer()
  for j in range(count):encode(t,raw[j*t['size']:(j+1)*t['size']],w)
  assert w.n==nb and (w.v<<r.at).to_bytes(len(z),'big')==z;cs.append(dict(coordinates=c['coordinates'],wireSHA=sha(z),wireBytes=len(z),rawSHA=sha(raw),rawBytes=len(raw),packedBits=nb,held=False))
 rows.append(dict(file=q['file'],externalLogicalExact=q['logicalExact'],tree=t,chunks=cs));print(q['file'],len(cs),q['logicalExact'],file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks']),rawBytes=sum(c['rawBytes'] for r in rows for c in r['chunks']),externalHeld=sum(len(r['chunks']) for r in rows if not r['externalLogicalExact'])),separators=(',',':')))
