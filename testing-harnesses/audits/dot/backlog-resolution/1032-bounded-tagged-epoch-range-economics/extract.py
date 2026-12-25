import pathlib,struct,hashlib,json,collections,sys
p=pathlib.Path(__file__).resolve().parent;src=p.parent/'tagged1027-study'/'corpus'
def v(n):
 a=bytearray()
 while n>=128:a.append((n&127)|128);n>>=7
 a.append(n);return a
def frames(b):
 assert b[:7]==b'ULog\x01\x12\x35' and b[7] in (0,1)
 ends=[len(b)]
 if b[18]==66:
  assert not (b[27]&~1) and not any(b[28:35])
  if b[27]&1:
   marks=[x for x in struct.unpack_from('<QQQ',b,35) if x];assert 16<min(marks)<=max(marks)<len(b);ends=marks+ends
 yield 0,16,None
 pos=16
 for end in ends:
  while pos<end:
   if pos+3>end:yield pos,end,None;pos=end;break
   size,typ=struct.unpack_from('<HB',b,pos);stop=pos+3+size
   if stop>end:yield pos,end,None;pos=end;break
   key=(struct.unpack_from('<H',b,pos+3)[0],size-2) if typ==68 and size>2 else None
   yield pos,stop,key;pos=stop
 assert pos==len(b)
def build(b,items):
 raw=bytearray();data=collections.defaultdict(bytearray);seq=[]
 for a,z,k in items:
  if k is None:
   raw+=b[a:z]
   if seq and seq[-1][0] is None:seq[-1]=(None,seq[-1][1]+z-a)
   else:seq.append((None,z-a))
  else:data[k]+=b[a+5:z];seq.append((k,0))
 keys=sorted(data);idx={k:i for i,k in enumerate(keys)};order=bytearray()
 for k,n in seq:
  if k is None:order+=v(0)+v(n)
  else:order+=v(idx[k]+1)
 return keys,[bytes(raw),bytes(order)]+[bytes(data[k]) for k in keys]
rows=[]
for name in ('sample.ulg','sample_logging_tagged_and_default_params.ulg'):
 b=(src/name).read_bytes();allfr=list(frames(b))
 assert allfr[0][0]==0 and allfr[-1][1]==len(b)
 assert all(x[1]==y[0] for x,y in zip(allfr,allfr[1:]))
 for cap in (262144,1048576,len(b)):
  groups=[];cur=[];a=0
  for f in allfr:
   if cur and f[1]-a>cap:
    groups.append(cur);cur=[];a=f[0]
   cur.append(f)
  if cur:groups.append(cur)
  epochs=[]
  for i,items in enumerate(groups):
   off,end=items[0][0],items[-1][1];keys,data=build(b,items);parts=[]
   for j,x in enumerate(data):
    fn=f'{name}-{cap}-{i}-{j}.bin';(p/'streams'/fn).write_bytes(x)
    parts.append(dict(file=fn,sha256=hashlib.sha256(x).hexdigest(),length=len(x)))
   epochs.append(dict(offset=off,length=end-off,sha256=hashlib.sha256(b[off:end]).hexdigest(),keys=keys,streams=parts))
  rows.append(dict(source=name,length=len(b),sha256=hashlib.sha256(b).hexdigest(),cap=cap,epochs=epochs))
(p/'geometry.json').write_text(json.dumps(rows,indent=2)+'\n');print('rows',len(rows),'epochs',sum(len(r['epochs']) for r in rows))
