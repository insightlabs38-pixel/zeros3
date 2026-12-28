import hashlib,json,pathlib,struct,sys
L=32768
class R:
 def __init__(self,b,at=0):self.b=b;self.at=at
 def take(self,n):
  assert n>=0 and self.at+n<=len(self.b);x=self.b[self.at:self.at+n];self.at+=n;return x
 def byte(self):return self.take(1)[0]
 def var(self):
  v=0
  for _ in range(5):
   b=self.byte();v=(v<<7)|(b&127)
   if b<128:assert v<1<<32;return v
  raise ValueError('uint7')
 def alphabet(self):
  s=self.byte();a=[];run=0
  while True:
   assert s not in a and 0<=s<256;a.append(s)
   if run:run-=1;s+=1
   elif s<255 and self.b[self.at]==s+1:s=self.byte();run=self.byte()
   else:s=self.byte()
   if s==0:return a
def norm(freq,bits):
 total=sum(freq);M=1<<bits
 if not total:return None
 assert total<=M and total&(total-1)==0
 f=[x*(M//total) for x in freq];cum=[];look=[];pos=0
 for s,n in enumerate(f):cum.append(pos);look.extend([s]*n);pos+=n
 assert pos==M;return f,cum,look
def tables(r,order):
 if not order:
  f=[0]*256
  for s in r.alphabet():f[s]=r.var()
  return 12,{0:norm(f,12)}
 flag=r.byte();bits=flag>>4;assert bits in (10,12) and not flag&14
 if flag&1:
  un,cn=r.var(),r.var();sub=R(r.take(cn));p,_,_=core(sub,un,4,False);assert sub.at==len(sub.b);source=R(p)
 else:source=r
 a=source.alphabet();out={}
 for i in a:
  f=[0]*256;run=0
  for j in a:
   if run:run-=1;continue
   f[j]=source.var()
   if not f[j]:run=source.byte()
  assert run==0;out[i]=norm(f,bits)
 if source is not r:assert source.at==len(source.b)
 return bits,out
def core(r,n,N,order):
 start=r.at;bits,tab=tables(r,order);endtable=r.at;M=1<<bits
 states=list(struct.unpack('<'+'I'*N,r.take(4*N)));last=[0]*N;out=bytearray(n);q=n//N
 assert all(L<=x<1<<31 for x in states)
 def get(j,pos):
  f,c,lookup=tab[last[j] if order else 0];x=states[j];res=x&(M-1);s=lookup[res];out[pos]=s
  x=(x>>bits)*f[s]+res-c[s]
  if x<L:x=(x<<16)|struct.unpack('<H',r.take(2))[0]
  assert x>=L;states[j]=x;last[j]=s
 if not order:
  for i in range(n):get(i%N,i)
 else:
  for i in range(q):
   for j in range(N):get(j,i+j*q)
  for i in range(q*N,n):get(N-1,i)
 terminal=states.copy();assert terminal==[L]*N
 emitted=[]
 def put(j,pos,prev):
  f,c,_=tab[prev if order else 0];s=out[pos];x=states[j];freq=f[s];limit=((L>>bits)<<16)*freq
  while x>=limit:emitted.append(x&65535);x>>=16
  states[j]=(x//freq)*M+(x%freq)+c[s]
 if not order:
  for i in range(n-1,-1,-1):put(i%N,i,0)
 else:
  for i in range(n-1,q*N-1,-1):put(N-1,i,out[i-1] if i>(N-1)*q else 0)
  for i in range(q-1,-1,-1):
   for j in range(N-1,-1,-1):p=i+j*q;put(j,p,out[p-1] if i else 0)
 rebuilt=r.b[start:endtable]+struct.pack('<'+'I'*N,*states)+b''.join(struct.pack('<H',x) for x in reversed(emitted))
 assert rebuilt==r.b[start:r.at]
 return bytes(out),rebuilt,dict(table=endtable-start,terminal=terminal)
def decode(raw,n,depth=0):
 assert depth<32
 r=R(raw);flag=r.byte();assert not flag&2
 if not flag&16:assert r.var()==n
 if flag&8:
  N=r.byte();assert N;lengths=[r.var() for _ in range(N)];prefix=r.at;parts=[];wires=[];stats=[]
  for i,l in enumerate(lengths):
   p,w,x=decode(r.take(l),n//N+(i<n%N),depth+1);parts.append(p);wires.append(w);stats.append(x)
  assert r.at==len(raw)
  return bytes(parts[i%N][i//N] for i in range(n)),raw[:prefix]+b''.join(wires),dict(flag=flag,stripes=stats,meta=prefix)
 N=32 if flag&4 else 4;length=n;mapping=None;packlen=0
 if flag&128:
  packlen=length;a=r.byte();assert 1<=a<=16;mapping=r.take(a);assert len(set(mapping))==a;length=r.var()
 selected=None;rlelen=0;runbytes=None
 if flag&64:
  rlelen=length;ml=r.var();length=r.var()
  if ml&1:meta=r.take(ml//2)
  else:
   cn=r.var();sub=R(r.take(cn));meta,_,_=core(sub,ml//2,N,False);assert sub.at==len(sub.b)
  mr=R(meta);a=mr.byte() or 256;selected=set(mr.take(a));assert len(selected)==a;runbytes=meta[mr.at:]
 prefix=r.at
 if flag&32:literal=r.take(length);wire=literal;detail={}
 else:literal,wire,detail=core(r,length,N,bool(flag&1))
 assert r.at==len(raw)
 p=literal
 if selected is not None:
  mr=R(runbytes);out=bytearray()
  for x in p:
   cnt=mr.var()+1 if x in selected else 1;assert cnt<=rlelen-len(out);out.extend(bytes([x])*cnt)
  assert len(out)==rlelen and mr.at==len(runbytes);p=bytes(out)
 packed=p;pad=0
 if mapping is not None:
  if len(mapping)==1:assert not p;p=mapping*packlen
  else:
   bits=1 if len(mapping)<=2 else 2 if len(mapping)<=4 else 4;per=8//bits;assert len(p)==(packlen+per-1)//per
   p=bytes(mapping[(packed[i//per]>>((i%per)*bits))&((1<<bits)-1)] for i in range(packlen))
   if packlen%per:pad=packed[-1]>>(packlen%per*bits)
 assert len(p)==n
 # Actual inverse from the decoded source and exact metadata.
 if mapping is not None:
  if len(mapping)==1:assert p==mapping*packlen;ip=b''
  else:
   idx={x:i for i,x in enumerate(mapping)};ip=bytearray((packlen+per-1)//per)
   for i,x in enumerate(p):ip[i//per]|=idx[x]<<((i%per)*bits)
   if packlen%per:ip[-1]|=pad<<(packlen%per*bits)
   ip=bytes(ip)
 else:ip=p
 if selected is not None:
  mr=R(runbytes);out=bytearray();at=0
  while at<len(ip):
   x=ip[at];cnt=mr.var()+1 if x in selected else 1;assert ip[at:at+cnt]==bytes([x])*cnt;out.append(x);at+=cnt
  assert mr.at==len(runbytes) and at==len(ip);ip=bytes(out)
 assert ip==literal
 return p,raw[:prefix]+wire,dict(flag=flag,meta=prefix,padding=pad,**detail)
def recipe_of(raw,facts):
 head=raw[:facts['meta']];flag=head[0]
 if flag&8:
  r=R(head);r.byte()
  if not flag&16:r.var()
  N=r.byte();lengths=[r.var() for _ in range(N)];assert r.at==len(head)
  at=len(head);children=[]
  for i,n in enumerate(lengths):
   children.append(recipe_of(raw[at:at+n],facts['stripes'][i]));at+=n
  assert at==len(raw)
  return (head,b'',0,children)
 tab=raw[len(head):len(head)+facts.get('table',0)]
 return (head,tab,facts.get('padding',0),[])
def var_size(n):
 out=[]
 while n>=128:out.append(n&127);n>>=7
 out.append(n);return bytes([v|128 for v in reversed(out[1:])]+[out[0]])
def recipe_wire(rec):
 h,t,pad,kids=rec
 out=var_size(len(h))+h+var_size(len(t))+t+bytes([pad])+var_size(len(kids))
 for c in kids:
  b=recipe_wire(c);out+=var_size(len(b))+b
 return out
def parse_wire(raw):
 r=R(raw);h=r.take(r.var());t=r.take(r.var());pad=r.byte();kids=[]
 for _ in range(r.var()):kids.append(parse_wire(r.take(r.var())))
 assert r.at==len(raw)
 return h,t,pad,kids
def inverse_core(p,prefix,N,order):
 r=R(prefix);bits,tab=tables(r,order);assert r.at==len(prefix);M=1<<bits;q=len(p)//N
 states=[L]*N;emit=[]
 def put(j,pos,prev):
  f,c,_=tab[prev if order else 0];s=p[pos];x=states[j];freq=f[s];assert freq
  lim=((L>>bits)<<16)*freq
  while x>=lim:emit.append(x&65535);x>>=16
  states[j]=(x//freq)*M+(x%freq)+c[s]
 if not order:
  for i in range(len(p)-1,-1,-1):put(i%N,i,0)
 else:
  for i in range(len(p)-1,q*N-1,-1):put(N-1,i,p[i-1] if i>(N-1)*q else 0)
  for i in range(q-1,-1,-1):
   for j in range(N-1,-1,-1):pos=i+j*q;put(j,pos,p[pos-1] if i else 0)
 return prefix+struct.pack('<'+'I'*N,*states)+b''.join(struct.pack('<H',x) for x in reversed(emit))
def replay_recipe(p,rec):
 head,table,pad,kids=rec;r=R(head);flag=r.byte()
 if not flag&16:assert r.var()==len(p)
 if flag&8:
  N=r.byte();sizes=[r.var() for _ in range(N)];assert N==len(kids) and r.at==len(head) and not table
  parts=[replay_recipe(p[i::N],kids[i]) for i in range(N)]
  assert list(map(len,parts))==sizes;return head+b''.join(parts)
 assert not kids;N=32 if flag&4 else 4;length=len(p);mapping=None;packlen=0
 if flag&128:
  packlen=length;a=r.byte();assert 1<=a<=16;mapping=r.take(a);assert len(set(mapping))==a;length=r.var()
 selected=None;rlelen=0;runbytes=None
 if flag&64:
  rlelen=length;ml=r.var();length=r.var()
  if ml&1:meta=r.take(ml//2)
  else:
   cn=r.var();sub=R(r.take(cn));meta,_,_=core(sub,ml//2,N,False);assert sub.at==len(sub.b)
  mr=R(meta);ns=mr.byte() or 256;selected=set(mr.take(ns));assert len(selected)==ns;runbytes=meta[mr.at:]
 assert r.at==len(head)
 if mapping is not None:
  if len(mapping)==1:assert p==mapping*packlen;ip=b'';assert pad==0
  else:
   bits=1 if len(mapping)<=2 else 2 if len(mapping)<=4 else 4;per=8//bits;idx={x:i for i,x in enumerate(mapping)}
   ip=bytearray((len(p)+per-1)//per)
   for i,x in enumerate(p):ip[i//per]|=idx[x]<<((i%per)*bits)
   if packlen%per:ip[-1]|=pad<<(packlen%per*bits)
   else:assert pad==0
   ip=bytes(ip)
 else:ip=p;assert pad==0
 if selected is not None:
  assert len(ip)==rlelen;mr=R(runbytes);out=bytearray();at=0
  while at<len(ip):
   x=ip[at];nr=mr.var()+1 if x in selected else 1;assert len(ip)-at>=nr and ip[at:at+nr]==bytes([x])*nr;out.append(x);at+=nr
  assert at==len(ip) and mr.at==len(mr.b);ip=bytes(out)
 assert len(ip)==length
 if flag&32:assert not table;wire=ip
 else:wire=inverse_core(ip,table,N,bool(flag&1))
 return head+wire
src=pathlib.Path(sys.argv[1]);official=json.load(open(sys.argv[2]));gen=pathlib.Path(sys.argv[3]);generated=json.load(open(sys.argv[4]));out=[];seen=set()
def check(raw,x,tag):
 p,w,details=decode(raw,x['decoded']);assert w==raw and hashlib.sha256(p).hexdigest()==x['plain_sha']
 recipe=recipe_wire(recipe_of(raw,details))
 # Drop the original compressed input from the replay interface entirely.
 restored=replay_recipe(p,parse_wire(recipe));assert restored==raw
 out.append(dict(source=tag,wire_sha=hashlib.sha256(raw).hexdigest(),compressed=len(raw),decoded=len(p),recipe_bytes=len(recipe),exact=True))
for x in official['rows']:
 if x['method']!=5:continue
 raw=(src/x['source']).read_bytes()[x['offset']:x['offset']+x['compressed']];assert hashlib.sha256(raw).hexdigest()==x['original_sha']
 check(raw,x,'actual')
for x in generated:
 if x['wire_sha'] in seen:continue
 seen.add(x['wire_sha']);raw=(gen/(x['wire_sha']+'.rans')).read_bytes();assert hashlib.sha256(raw).hexdigest()==x['wire_sha']
 check(raw,x,'generated')
print(json.dumps(out,indent=2))
