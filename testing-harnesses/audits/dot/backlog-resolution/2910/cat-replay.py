import hashlib,json,pathlib,struct,sys
class R:
 def __init__(self,data,at=0):self.data=data;self.at=at
 def byte(self):return self.take(1)[0]
 def take(self,n):
  assert n>=0 and self.at+n<=len(self.data);p=self.data[self.at:self.at+n];self.at+=n;return p
 def var(self):
  v=0
  for i in range(5):
   b=self.byte();v=(v<<7)|(b&127)
   if b<128:assert v<1<<32;return v
  raise ValueError("uint7")
 def alphabet(self):
  s=self.byte();a=[];run=0
  while True:
   assert s not in a and s<256;a.append(s)
   if run:run-=1;s+=1
   elif s<255 and self.data[self.at]==s+1:s=self.byte();run=self.byte()
   else:s=self.byte()
   if s==0:return a
def core0(data,n):
 r=R(data);f=[0]*256
 for s in r.alphabet():f[s]=r.var()
 total=sum(f);assert total and total<=4096 and total&(total-1)==0
 scale=4096//total;f=[x*scale for x in f];c=[];lookup=[];v=0
 for s,x in enumerate(f):c.append(v);lookup.extend([s]*x);v+=x
 states=list(struct.unpack('<4I',r.take(16)));out=bytearray()
 for i in range(n):
  j=i&3;x=states[j];res=x&4095;s=lookup[res];out.append(s);x=(x>>12)*f[s]+res-c[s]
  if x<32768:x=(x<<16)|struct.unpack('<H',r.take(2))[0]
  states[j]=x
 assert r.at==len(data) and states==[32768]*4
 return bytes(out)
def transform(raw,n):
 r=R(raw);flags=r.byte();assert flags in (0xa0,0x60,0xe0)
 assert r.var()==n;length=n;mapping=None;pack_len=0;packed_expected=None
 if flags&128:
  pack_len=length;ns=r.byte();assert 1<=ns<=16
  mapping=r.take(ns);assert len(set(mapping))==ns
  length=r.var();packed_expected=length
 selected=None;meta=None;rle_len=0;meta_compressed=False
 if flags&64:
  rle_len=length;ml=r.var();length=r.var()
  if ml&1:meta=r.take(ml//2)
  else:
   meta_compressed=True;cn=r.var();meta=core0(r.take(cn),ml//2)
  mr=R(meta);ns=mr.byte() or 256;selected=set(mr.take(ns));assert len(selected)==ns
  lengths=meta[mr.at:]
 prefix=r.at;cat=r.take(length);assert r.at==len(raw)
 d=cat
 if selected is not None:
  runs=R(lengths);q=bytearray()
  for x in cat:
   nrun=runs.var()+1 if x in selected else 1;assert nrun<=rle_len-len(q);q.extend(bytes([x])*nrun)
  assert runs.at==len(lengths) and len(q)==rle_len;d=bytes(q)
 packed=d
 padding=0;bits=0
 if mapping is not None:
  assert len(packed)==packed_expected
  if len(mapping)==1:
   assert not packed;d=bytes([mapping[0]])*pack_len
  else:
   bits=1 if len(mapping)<=2 else 2 if len(mapping)<=4 else 4
   per=8//bits;assert len(packed)==(pack_len+per-1)//per
   d=bytes(mapping[(packed[i//per]>>((i%per)*bits))&((1<<bits)-1)] for i in range(pack_len))
   if pack_len%per:padding=packed[-1]>>(pack_len%per*bits)
 # Inverse from decoded source and preserved exact metadata, including observed
 # padding value (not a producer normalization assumption).
 if mapping is not None:
  if len(mapping)==1:assert d==bytes([mapping[0]])*pack_len;ip=b''
  else:
   per=8//bits;idx={x:i for i,x in enumerate(mapping)};p=bytearray((pack_len+per-1)//per)
   for i,x in enumerate(d):p[i//per]|=idx[x]<<((i%per)*bits)
   if pack_len%per:p[-1]|=padding<<(pack_len%per*bits)
   ip=bytes(p)
 else:ip=d
 if selected is not None:
  runs=R(lengths);q=bytearray();at=0
  while at<len(ip):
   x=ip[at];nr=runs.var()+1 if x in selected else 1
   assert ip[at:at+nr]==bytes([x])*nr;q.append(x);at+=nr
  assert at==len(ip) and runs.at==len(lengths);ip=bytes(q)
 rebuilt=raw[:prefix]+ip
 return d,dict(flags=flags,metadata_bytes=prefix,cat_bytes=len(cat),rle_metadata_compressed=meta_compressed,padding=padding,exact_replay=rebuilt==raw)
src=pathlib.Path(sys.argv[1]);ref=json.load(open(sys.argv[2]));out=[]
for x in ref['rows']:
 if x['method']!=5 or x['profile']&255 not in (0xa0,0x60,0xe0):continue
 raw=(src/x['source']).read_bytes()[x['offset']:x['offset']+x['compressed']]
 try:
  p,r=transform(raw,x['decoded']);assert len(p)==x['decoded'] and hashlib.sha256(p).hexdigest()==x['plain_sha'];out.append(dict(source=x['source'],offset=x['offset'],compressed=len(raw),decoded=len(p),plain_sha=x['plain_sha'],**r))
 except Exception as e:out.append(dict(source=x['source'],offset=x['offset'],compressed=len(raw),decoded=x['decoded'],error=type(e).__name__+': '+str(e)))
print(json.dumps(out,indent=2))
