"""General unsigned/signed and no-preprocess/restricted CCSDS physical exact replay."""
import pathlib,sys,json,hashlib,math,collections,numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4409/reference.py').read_text();exec(s[s.index('class Bits:'):s.index('def decode(')])
def geometry(width,flags):
 restricted=bool(flags&16);assert not restricted or width<=4
 return (1 if width<=2 else 2) if restricted else 3 if width<=8 else 4 if width<=16 else 5
def decode(b,width,block,rsi,count,flags):
 idbits=geometry(width,flags);rawid=(1<<idbits)-1;limit=(1<<width)-1;pp=bool(flags&8);sign=1<<(width-1) if flags&1 else 0;blocks=(count+block-1)//block
 rd=Bits(b);out=[];recipe=[];prev=0;i=0
 while i<blocks:
  code=rd.read(idbits);first=pp and i%rsi==0;start=len(out);low=-1;run=1;reference=None
  if code==0:
   low=rd.read(1)
   if first:reference=rd.read(width)
   if low==0:
    fs=rd.unary();run=fs+1
    if run==5:run=min(rsi-i%rsi,64-(i%rsi)%64)
    elif run>5:run-=1
    assert (i+run<=blocks or fs==4) and i%rsi+run<=rsi
    mapped=[0]*(run*block-int(first));recipe.append([code,low,fs])
   else:
    mapped=[]
    for j in range(block//2):
     g=rd.unary();s=(math.isqrt(8*g+1)-1)//2;y=g-s*(s+1)//2;x=s-y
     if first and j==0:assert x==0;mapped.append(y)
     else:mapped.extend((x,y))
    recipe.append([code,low,0])
  elif code==rawid:
   mapped=[rd.read(width) for _ in range(block)]
   if first:reference=mapped.pop(0)
   recipe.append([code,-1,0])
  else:
   k=code-1;n=block-int(first)
   if first:reference=rd.read(width)
   fs=[rd.unary() for _ in range(n)];mapped=[(x<<k)|rd.read(k) for x in fs];recipe.append([code,-1,0])
  if first:prev=reference^sign;out.append(reference)
  for d in mapped:
   assert 0<=d<=limit,(width,flags,i,code,low,d,limit,rd.at)
   if pp:prev=inverse(prev,d,limit);out.append(prev^sign)
   else:out.append(d)
  assert len(out)-start==run*block;i+=run
 tail=len(b)*8-rd.at;assert 0<=tail<8 and rd.read(tail)==0
 return out,recipe
def encode(values,recipe,width,block,rsi,flags):
 idbits=geometry(width,flags);rawid=(1<<idbits)-1;limit=(1<<width)-1;pp=bool(flags&8);sign=1<<(width-1) if flags&1 else 0;wr=Writer();prev=0;i=0
 for code,low,fs in recipe:
  first=pp and i%rsi==0;run=1
  if code==0 and low==0:
   run=fs+1
   if run==5:run=min(rsi-i%rsi,64-(i%rsi)%64)
   elif run>5:run-=1
  seq=values[i*block:(i+run)*block];assert len(seq)==run*block
  if first:ref=seq[0];prev=ref^sign;seq=seq[1:]
  mapped=[]
  for x in seq:
   if pp:d=forward(prev,x^sign,limit);assert inverse(prev,d,limit)==x^sign;prev=x^sign;mapped.append(d)
   else:mapped.append(x)
  wr.put(code,idbits)
  if code==0:
   wr.put(low,1)
   if first:wr.put(ref,width)
   if low==0:assert not any(mapped);wr.unary(fs)
   else:
    if first:mapped.insert(0,0)
    for j in range(0,len(mapped),2):x,y=mapped[j:j+2];s=x+y;wr.unary(s*(s+1)//2+y)
  elif code==rawid:
   if first:wr.put(ref,width)
   for d in mapped:wr.put(d,width)
  else:
   if first:wr.put(ref,width)
   k=code-1
   for d in mapped:wr.unary(d>>k)
   for d in mapped:wr.put(d&((1<<k)-1),k)
  i+=run
 assert i*block==len(values);return wr.finish()
def canonical(values,width,block,rsi,flags):
 idbits=geometry(width,flags);rawid=(1<<idbits)-1;limit=(1<<width)-1;pp=bool(flags&8);sign=1<<(width-1) if flags&1 else 0;kmax=rawid-2
 values=list(values);values.extend([values[-1]]*((-len(values))%block));nb=len(values)//block;parts=[];prev=0
 for i in range(nb):
  seq=values[i*block:(i+1)*block];first=pp and i%rsi==0
  if first:prev=seq[0]^sign;seq=seq[1:]
  mapped=[]
  for v in seq:
   if pp:mapped.append(forward(prev,v^sign,limit));prev=v^sign
   else:mapped.append(v)
  parts.append(mapped)
 i=0;kprev=0;recipe=[];extra=0
 while i<nb:
  mapped=parts[i];first=pp and i%rsi==0
  if not any(mapped):
   boundary=i+min(rsi-i%rsi,64-(i%rsi)%64);end=i+1
   while end<min(boundary,nb) and not any(parts[end]):end+=1
   run=end-i
   if run>4 and (end==boundary or end==nb):
    fs=4
    if end==nb and end<boundary:extra=(boundary-end)*block
   elif run>=5:fs=run
   else:fs=run-1
   recipe.append([0,0,fs]);i=end;continue
  if idbits>1:
   costs=[sum((d>>k)+k+1 for d in mapped) for k in range(kmax+1)];sl=min(costs);ks=[k for k,v in enumerate(costs) if v==sl];kprev=min(ks,key=lambda k:(abs(k-kprev),k))
  else:sl=1<<63
  unc=len(mapped)*width;mm=([0] if first else [])+mapped;se=1+sum((mm[j]+mm[j+1])*(mm[j]+mm[j+1]+1)//2+mm[j+1]+1 for j in range(0,len(mm),2))
  if sl<unc:code=kprev+1 if sl<se else 0
  else:code=rawid if unc<=se else 0
  recipe.append([code,1 if code==0 else -1,0]);i+=1
 if extra:values.extend([values[-1]]*extra)
 return encode(values,recipe,width,block,rsi,flags),recipe
rows=[]
for q in json.load(open('studies/4415/out/result.json'))['rows']:
 if q['status']!='exact':continue
 b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA'];x,old=decode(b,q['width'],q['block'],q['rsi'],q['count'],q['flags']);assert sha(np.asarray(x[:q['count']],dtype='>u4').tobytes())==q['codeSHA'],q['file']
 assert encode(x,old,q['width'],q['block'],q['rsi'],q['flags'])==b
 again,new=canonical(x[:q['count']],q['width'],q['block'],q['rsi'],q['flags']);rows.append(dict(file=q['file'],flags=q['flags'],width=q['width'],canonicalExact=again==b,recipeExact=old==new,tail=len(x)-q['count'],tailRepeat=all(v==x[q['count']-1] for v in x[q['count']:])));print(q['file'],again==b,file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'fields':len(rows),'exact':sum(r['canonicalExact'] for r in rows)},separators=(',',':')))
