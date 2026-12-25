import pathlib,struct,hashlib,zlib,time,collections,json
P=pathlib.Path(__file__).resolve().parent
U=struct.Struct('<H');Q=struct.Struct('<Q');magic=b'ZSDM01'
def v(n):
 a=bytearray()
 while n>=128:a.append((n&127)|128);n>>=7
 a.append(n);return bytes(a)
def readv(b,p):
 n=0
 for j in range(10):
  if p>=len(b):raise ValueError('truncated')
  c=b[p];p+=1;n|=(c&127)<<(j*7)
  if c<128:return n,p
 raise ValueError('varint')
def groups(b):
 if len(b)<16 or b[:7]!=b'ULog\x01\x12\x35' or b[7] not in (0,1):return None
 ends=[len(b)]
 if len(b)>=59 and b[18]==ord('B') and U.unpack_from(b,16)[0]>=40:
  inc=b[27:35]
  if inc[0]&~1 or any(inc[1:]):return None
  if inc[0]&1:
   marks=[Q.unpack_from(b,k)[0] for k in (35,43,51)]
   marks=[x for x in marks if x]
   if not marks or marks!=sorted(set(marks)) or any(x<=16 or x>=len(b) for x in marks):return None
   ends=marks+ends
 raw=bytearray(b[:16]);seq=[(None,16)];data=collections.defaultdict(bytearray);pos=16;nt=0;tail=0
 def literal(x):
  raw.extend(x)
  if seq and seq[-1][0] is None:seq[-1]=(None,seq[-1][1]+len(x))
  else:seq.append((None,len(x)))
 for end in ends:
  while pos<end:
   if pos+3>end:
    tail+=end-pos;literal(b[pos:end]);pos=end;break
   size=U.unpack_from(b,pos)[0];typ=b[pos+2];stop=pos+3+size
   if stop>end:
    tail+=end-pos;literal(b[pos:end]);pos=end;break
   if typ==ord('D') and size>=2:
    key=(U.unpack_from(b,pos+3)[0],size-2)
    if key[1]:
     data[key]+=b[pos+5:stop];seq.append((key,0));nt+=1
    else:literal(b[pos:stop])
   else:literal(b[pos:stop])
   pos=stop
 keys=sorted(data);idx={k:i for i,k in enumerate(keys)}
 schedule=bytearray()
 for k,n in seq:
  if k is None:schedule+=v(0)+v(n)
  else:schedule+=v(idx[k]+1)
 return bytes(raw),bytes(schedule),keys,[bytes(data[k]) for k in keys],nt,tail,len(ends)

def blob(raw,block,level):
 parts=[raw[i:i+block] for i in range(0,len(raw),block)]
 out=bytearray(v(len(raw))+v(len(parts)))
 for p in parts:
  z=zlib.compress(p,level)
  if len(z)>=len(p):out+=v(0)+v(len(p))+p
  else:out+=v(len(z))+v(len(p))+z
 return bytes(out)
def unblob(b,p):
 size,p=readv(b,p);n,p=readv(b,p);out=bytearray()
 for _ in range(n):
  z,p=readv(b,p);u,p=readv(b,p);k=z or u
  if p+k>len(b):raise ValueError('short blob')
  x=zlib.decompress(b[p:p+k]) if z else b[p:p+k];p+=k
  if len(x)!=u:raise ValueError('blob length')
  out+=x
 if len(out)!=size:raise ValueError('blob size')
 return bytes(out),p
def encode(b,block,level,grouped):
 g=groups(b) if grouped else None
 header=magic+bytes([bool(g)])+v(len(b))+hashlib.sha256(b).digest()
 if not g:return header+blob(b,block,level),None
 raw,schedule,keys,streams,*_=g
 out=bytearray(header+v(len(keys)))
 for (mid,size),data in zip(keys,streams):out+=U.pack(mid)+v(size)+blob(data,block,level)
 out+=blob(raw,block,level)+blob(schedule,block,level)
 return bytes(out),g
def decode(b):
 if b[:6]!=magic:raise ValueError('magic')
 mode=b[6];n,p=readv(b,7);sha=b[p:p+32];p+=32
 if mode==0:out,p=unblob(b,p)
 elif mode==1:
  k,p=readv(b,p);keys=[];streams=[]
  for _ in range(k):
   mid=U.unpack_from(b,p)[0];p+=2;size,p=readv(b,p);x,p=unblob(b,p)
   keys.append((mid,size));streams.append(x)
  raw,p=unblob(b,p);seq,p=unblob(b,p);q=0;pos=0;cur=[0]*k;out=bytearray()
  while q<len(seq):
   i,q=readv(seq,q)
   if i==0:
    l,q=readv(seq,q);out+=raw[pos:pos+l];pos+=l
   else:
    i-=1;mid,l=keys[i];at=cur[i];out+=U.pack(l+2)+b'D'+U.pack(mid)+streams[i][at:at+l];cur[i]+=l
  if pos!=len(raw) or any(c!=len(x) for c,x in zip(cur,streams)):raise ValueError('unused bytes')
 else:raise ValueError('mode')
 if p!=len(b) or len(out)!=n or hashlib.sha256(out).digest()!=sha:raise ValueError('whole proof')
 return bytes(out)
def main():
 rows=[]
 for f in sorted((P/'corpus').glob('*.ulg')):
  b=f.read_bytes()
  for block in (65536,262144):
   for lev in (1,6,9):
    for mode in (False,True):
     t=time.perf_counter_ns();frame,g=encode(b,block,lev,mode);encode_ns=time.perf_counter_ns()-t
     # Materialize frame as standalone bytes; inverse has no source access.
     path=P/'temporary.frame';path.write_bytes(frame);t=time.perf_counter_ns();out=decode(path.read_bytes());decode_ns=time.perf_counter_ns()-t;path.unlink()
     assert out==b
     row=dict(fixture=f.name,source_bytes=len(b),sha=hashlib.sha256(b).hexdigest(),block=block,level=lev,mode='grouped' if mode else 'original',frame_bytes=len(frame),encode_ns=encode_ns,decode_ns=decode_ns,groups=len(g[2]) if g else 0,records=g[4] if g else 0,raw_tail=g[5] if g else 0,segments=g[6] if g else 0)
     rows.append(row);print(json.dumps(row),flush=True)
 (P/'panel.json').write_text(json.dumps(rows,indent=2)+'\n')
if __name__=='__main__':main()
