import hashlib,json,pathlib,struct,sys
L=1<<15;M=4096
class Reader:
 def __init__(self,raw):self.raw=raw;self.at=1
 def byte(self):
  assert self.at<len(self.raw);v=self.raw[self.at];self.at+=1;return v
 def peek(self):
  assert self.at<len(self.raw);return self.raw[self.at]
 def uint7(self):
  v=0
  for _ in range(5):
   b=self.byte();v=(v<<7)|(b&127)
   if b<128:assert v<1<<32;return v
  raise ValueError("uint7 length")
 def alphabet(self):
  s=self.byte();out=[];run=0
  while True:
   assert s not in out and 0<=s<256;out.append(s)
   if run:run-=1;s+=1
   elif s<255 and self.peek()==s+1:s=self.byte();run=self.byte()
   else:s=self.byte()
   if s==0:return out
def replay(raw,n):
 assert raw[0]==0
 r=Reader(raw);assert r.uint7()==n
 a=r.alphabet();freq=[0]*256
 for s in a:
  f=r.uint7();assert f>0
  freq[s]=f
 tot=sum(freq);assert 0<tot<=M and tot&(tot-1)==0
 scale=M//tot;freq=[f*scale for f in freq];cum=[];lookup=[];x=0
 for s,f in enumerate(freq):
  cum.append(x);lookup.extend([s]*f);x+=f
 assert len(lookup)==M
 table_end=r.at;states=list(struct.unpack_from('<4I',raw,r.at));r.at+=16
 assert all(L<=x<1<<31 for x in states)
 out=bytearray(n)
 for i in range(n):
  j=i&3;x=states[j];res=x&(M-1);s=lookup[res];out[i]=s
  x=(x>>12)*freq[s]+res-cum[s]
  if x<L:x=(x<<16)|struct.unpack_from('<H',raw,r.at)[0];r.at+=2
  assert x>=L;states[j]=x
 exact_input=r.at==len(raw);end=states.copy();emit=[]
 for i in range(n-1,-1,-1):
  j=i&3;s=out[i];f=freq[s];x=states[j];limit=((L>>12)<<16)*f
  while x>=limit:emit.append(x&65535);x>>=16
  states[j]=(x//f)*M+(x%f)+cum[s]
 rebuilt=raw[:table_end]+struct.pack('<4I',*states)+b''.join(struct.pack('<H',x) for x in reversed(emit))
 return out,dict(table_bytes=table_end-1,raw_frequency_sum=tot,terminal_states=end,consumed_all=exact_input,exact_replay=rebuilt==raw,replayed_size=len(rebuilt))
src=pathlib.Path(sys.argv[1]);ref=json.load(open(sys.argv[2]));out=[]
for x in ref['rows']:
 if x['method']!=5 or x['profile']!=0:continue
 raw=(src/x['source']).read_bytes()[x['offset']:x['offset']+x['compressed']]
 try:
  p,r=replay(raw,x['decoded']);assert hashlib.sha256(p).hexdigest()==x['plain_sha'];out.append(dict(source=x['source'],offset=x['offset'],compressed=len(raw),decoded=len(p),plain_sha=x['plain_sha'],**r))
 except Exception as e:out.append(dict(source=x['source'],offset=x['offset'],compressed=len(raw),decoded=x['decoded'],error=type(e).__name__+': '+str(e)))
print(json.dumps(out,indent=2))
