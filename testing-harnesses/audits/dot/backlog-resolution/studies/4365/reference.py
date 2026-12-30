"""Canonical IRAF PLIO line-list encode; compare immutable producer wire."""
import pathlib,json,struct,hashlib,os
root=pathlib.Path('/workspace/scratch/59970b1bf780')
sha=lambda b:hashlib.sha256(b).hexdigest()
def decode(w,count):
 a=struct.unpack('>'+str(len(w)//2)+'H',w); i=3 if a[1]==0 else 7;out=[];high=1
 while i<len(a):
  op,k=divmod(a[i],4096);i+=1
  if op==1:high=k+4096*a[i];i+=1
  elif op in (2,3,6,7):high+=k if op in (2,6) else -k
  if op==0:out.extend([0]*k)
  elif op==4:out.extend([high]*k)
  elif op==5:out.extend([0]*(k-1)+[high])
  elif op in (6,7):out.append(high)
 assert len(out)==count
 return out
def encode(vals,legacy):
 words=[];h=1;zero=0;i=0
 while i<len(vals):
  v=vals[i];j=i+1
  while j<len(vals) and vals[j]==v:j+=1
  n=j-i;i=j
  if v==0:zero+=n;continue
  d=v-h
  if d:
   h=v
   if abs(d)>4095:words.extend([4096+(v&4095),v>>12])
   else:
    words.append((8192 if d>0 else 12288)+abs(d))
    if n==1 and not zero:words[-1]|=16384;continue
  prev_zero=zero>0
  while zero>0:words.append(min(4095,zero));zero-=4095
  if n==1 and prev_zero:
   words[-1]+=20481;zero=0;prev_zero=False;continue
  zero=0
  while n:words.append(16384+min(4095,n));n-=min(4095,n)
  prev_zero=False
 if zero:
  while zero>0:words.append(min(4095,zero));zero-=4095
 length=len(words)+(3 if legacy else 7)
 head=[0,0,length] if legacy else [0,7,65436,length%32768,length//32768,0,0]
 return struct.pack('>'+str(length)+'H',*(head+words))
rows=[]
for idx,sub in [(4268,'zs-fits4188'),(4269,'zs-plio4269-b'),(4280,'zs-plio4280')]:
 for f in json.loads(pathlib.Path(f'studies/{idx}/out/result.json').read_text()):
  base=pathlib.Path(os.environ.get({4268:'ZS4188_INPUT',4269:'ZS4269_INPUT',4280:'ZS4280_INPUT'}[idx],str(root/sub)))
  b=(base/f['file']).read_bytes();assert sha(b)==f['sourceSHA']
  ts=f.get('tiles',[f])
  for q in ts:
   w=b[q['offset']:q['offset']+q['wireBytes']];assert sha(w)==q['wireSHA']
   vals=decode(w,q['count']);raw=b''.join(v.to_bytes(q['width'],'big') for v in vals);assert sha(raw)==q['decodedSHA']
   got=encode(vals,idx==4280)
   rows.append(dict(file=f['file'],row=q.get('row',0),count=q['count'],wire=len(w),canonical=len(got),exact=w==got,sha=sha(got)))
print(json.dumps({'rows':rows,'total':len(rows),'exact':sum(q['exact'] for q in rows),'original':sum(q['wire'] for q in rows),'canonical':sum(q['canonical'] for q in rows)},separators=(',',':')))
