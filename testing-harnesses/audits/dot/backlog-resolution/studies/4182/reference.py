import ctypes as C,pathlib,sys,json,hashlib,math,struct,collections,random
import numpy as np
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;P=C.c_void_p
sha=lambda b:hashlib.sha256(b).hexdigest()
for w,s in [(1,'_byte'),(2,'_short'),(4,'')]:
 f=getattr(lib,'fits_rcomp'+s);f.argtypes=[P,I,P,I,I];f.restype=I
 f=getattr(lib,'fits_rdecomp'+s);f.argtypes=[P,I,P,I,I];f.restype=I
def comp(b,w,block):
 a=np.frombuffer(b,dtype='>i'+str(w)).astype('=i'+str(w));out=C.create_string_buffer(len(b)*2+1024)
 f=getattr(lib,'fits_rcomp'+{1:'_byte',2:'_short',4:''}[w]);n=f(P(a.ctypes.data),len(a),C.cast(out,P),len(out),block);assert n>0
 return out.raw[:n]
def uncomp(b,w,block,n):
 inb=C.create_string_buffer(b);out=np.empty(n,dtype='=u'+str(w));f=getattr(lib,'fits_rdecomp'+{1:'_byte',2:'_short',4:''}[w]);assert f(C.cast(inb,P),len(b),P(out.ctypes.data),n,block)==0
 return out.astype('>u'+str(w)).tobytes()
class Bits:
 def __init__(self,b):self.b=b;self.p=0
 def read(self,n):
  assert 0<=n<=32 and self.p+n<=len(self.b)*8
  v=0
  while n:
   k=min(n,8-self.p%8);v=(v<<k)|((self.b[self.p//8]>>(8-self.p%8-k))&((1<<k)-1));self.p+=k;n-=k
  return v
def reference(wire,w,block,n):
 bits=Bits(wire);width=w*8;mask=(1<<width)-1;last=bits.read(width);fsbits={1:3,2:4,4:5}[w];fsmax={1:6,2:14,4:25}[w];out=[];modes=collections.Counter()
 while len(out)<n:
  marker=bits.read(fsbits);assert marker<=fsmax+1
  modes[marker]+=1;count=min(n-len(out),block)
  for j in range(count):
   if marker==0:u=0
   elif marker==fsmax+1:u=bits.read(width)
   else:
    k=marker-1;v=0
    while bits.read(1)==0:
     v+=1;assert v<=mask>>k
    u=(v<<k)|bits.read(k);assert u<=mask
   d=(u>>1) if u%2==0 else -(u>>1)-1
   last=(last+d)&mask;out.append(last)
 tail=len(wire)*8-bits.p;assert tail<8 and bits.read(tail)==0
 return b''.join(v.to_bytes(w,'big') for v in out),dict(modes)
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text());tables=json.loads(pathlib.Path('studies/4180/out/result.json').read_text())['tables']
lookup={q['name']:q for q in fit['sources']}
rows=[]
def preserve(name,wire,raw,w,block,kind):
 n=len(raw)//w;ref,m=reference(wire,w,block,n);assert ref==raw and uncomp(wire,w,block,n)==raw,(name,w,block,n)
 re=comp(raw,w,block);i=len(rows);wf=f'w-{i}.bin';pf=f'p-{i}.bin'
 (out/wf).write_bytes(wire);(out/pf).write_bytes(raw)
 rows.append(dict(name=name,kind=kind,width=w,block=block,count=n,wire=wf,decoded=pf,wireSHA=sha(wire),decodedSHA=sha(raw),wireBytes=len(wire),decodedBytes=len(raw),reencodeExact=re==wire,modes=m))
for t in tables:
 if not t['zimage']:continue
 f=lookup[t['file']];b=(root/t['file']).read_bytes();h=f['physical'][t['hdu']]
 m={}
 for o in range(h['head'],h['data'],80):
  q=b[o:o+80];key=q[:8].decode().strip()
  if q[8:10]!=b'= ':continue
  v=q[10:].decode().strip();m[key]=v.split("'",2)[1].strip() if v.startswith("'") else v.split('/',1)[0].strip()
 assert m['ZCMPTYPE']=='RICE_1' and int(m['ZBITPIX'])==16
 dims=[int(m['ZNAXIS'+str(i+1)]) for i in range(int(m['ZNAXIS']))];tiles=[int(m['ZTILE'+str(i+1)]) for i in range(len(dims))]
 w=int(m['ZVAL2']);block=int(m['ZVAL1']);grid=[(a+b-1)//b for a,b in zip(dims,tiles)]
 assert math.prod(grid)==len(t['descriptors'])
 for q in t['descriptors']:
  r=q['row'];count=1
  for a,b0,g in zip(dims,tiles,grid):count*=min(b0,a-(r%g)*b0);r//=g
  off=h['data']+h['heapOffset']+q['offset'];wire=b[off:off+q['size']];assert sha(wire)==q['sha'];raw=uncomp(wire,w,block,count)
  preserve(t['file']+'/'+str(q['row']),wire,raw,w,block,'original tile')
# Controlled CFITSIO producer on actual stored pixel slices, plus 8-bit high
# byte lane from those actual pixels (not an independently acquired 8-bit image).
seen=set()
for f in fit['sources']:
 if f['physical'] is None:continue
 b=(root/f['name']).read_bytes()
 for i,h in enumerate(f['physical']):
  w=h['bitpix']//8
  if h['kind'] not in ('PRIMARY','IMAGE') or w not in (2,4) or h['groups'] or h['logical']==0:continue
  raw=b[h['data']:h['data']+h['logical']];n=len(raw)//w
  for start in sorted(set([0,max(0,n//2-512),max(0,n-1024)])):
   a=raw[start*w:min(start+1024,n)*w]
   for k,part in [(w,a),(1,a[0::w])]:
    if (k,sha(part)) in seen:continue
    seen.add((k,sha(part)))
    for block in (16,32,64):
     name=f['name']+'/'+str(i)+'/'+str(start)+'/'+str(k)+'/'+str(block)
     preserve(name,comp(part,k,block),part,k,block,'actual pixel slice' if k==w else 'derived high-byte lane')
print(json.dumps(rows,separators=(',',':')))
